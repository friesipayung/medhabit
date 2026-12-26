// Package session mengurus akun, token, dan panggilan HTTP terautentikasi.
package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
	"github.com/friesipayung/medhabit/pkg/domain"
)

const (
	defaultBaseURL = "https://medhabit.fhs.my.id"
	tokenKey       = "medhabit.refresh_token"
)

// ErrSessionExpired menandakan refresh token tidak berlaku lagi.
var ErrSessionExpired = errors.New("sesi berakhir, silakan masuk kembali")

// APIError adalah error yang dikembalikan server.
type APIError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

// User adalah data akun dari server.
type User struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Timezone    string `json:"timezone"`
	Role        string `json:"role"`
}

// Settings adalah pengaturan akun ringkas.
type Settings struct {
	Timezone       string          `json:"timezone"`
	QuietStart     *string         `json:"quiet_start"`
	QuietEnd       *string         `json:"quiet_end"`
	AdvanceMinutes int             `json:"advance_minutes"`
	SnoozeMinutes  json.RawMessage `json:"snooze_minutes"`
	RefillReminder bool            `json:"refill_reminder"`
	Rev            int             `json:"rev"`
}

// MeResult adalah respons GET /me.
type MeResult struct {
	User     User     `json:"user"`
	Settings Settings `json:"settings"`
}

type authResult struct {
	User         User   `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// Device mengidentifikasi perangkat saat login.
type Device struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
}

// State adalah status sesi yang aman ditampilkan ke UI.
type State struct {
	Authenticated bool   `json:"authenticated"`
	UserID        string `json:"userId"`
	DisplayName   string `json:"displayName"`
	Email         string `json:"email"`
	BaseURL       string `json:"baseUrl"`
}

// Client menyimpan sesi dan melakukan panggilan HTTP.
type Client struct {
	st      *store.Store
	baseURL string
	http    *http.Client

	mu        sync.Mutex
	access    string
	refresh   string
	userID    string
	userName  string
	userEmail string
}

// New membuat client dengan URL server dari MEDHABIT_SERVER_URL atau produksi.
func New(st *store.Store) *Client {
	base := strings.TrimSpace(os.Getenv("MEDHABIT_SERVER_URL"))
	if base == "" {
		base = defaultBaseURL
	}
	return &Client{
		st:      st,
		baseURL: strings.TrimRight(base, "/"),
		http:    &http.Client{Timeout: 20 * time.Second},
	}
}

// SetBaseURL mengganti URL server untuk dev atau test.
func (c *Client) SetBaseURL(base string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.baseURL = strings.TrimRight(strings.TrimSpace(base), "/")
}

// BaseURL mengembalikan URL server aktif.
func (c *Client) BaseURL() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.baseURL
}

func (c *Client) tokenPath() string {
	return filepath.Join(filepath.Dir(c.st.Path()), "session.refresh")
}

func (c *Client) saveRefresh(token string) error {
	c.mu.Lock()
	c.refresh = token
	c.mu.Unlock()
	err := application.Mobile.SecureSet(tokenKey, token)
	if err == nil {
		return nil
	}
	if !errors.Is(err, application.ErrSecureStorageUnsupported) {
		return err
	}
	path := c.tokenPath()
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(token), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (c *Client) loadRefresh() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.refresh != "" {
		return c.refresh
	}
	if value, found, err := application.Mobile.SecureGet(tokenKey); err == nil && found {
		c.refresh = value
		return value
	}
	b, err := os.ReadFile(c.tokenPath())
	if err != nil {
		return ""
	}
	c.refresh = strings.TrimSpace(string(b))
	return c.refresh
}

func (c *Client) clearTokens() {
	c.mu.Lock()
	c.access = ""
	c.refresh = ""
	c.mu.Unlock()
	_ = application.Mobile.SecureDelete(tokenKey)
	_ = os.Remove(c.tokenPath())
}

// Clear menghapus token dan identitas sesi di perangkat.
func (c *Client) Clear() {
	c.clearTokens()
	c.mu.Lock()
	defer c.mu.Unlock()
	_ = c.st.DeleteMeta("user_id")
	_ = c.st.DeleteMeta("session_display_name")
	_ = c.st.DeleteMeta("session_email")
	c.userID, c.userName, c.userEmail = "", "", ""
}

func (c *Client) setUser(u User) {
	c.mu.Lock()
	c.userID = u.ID
	c.userName = u.DisplayName
	c.userEmail = u.Email
	base := c.baseURL
	c.mu.Unlock()
	_ = c.st.SetMeta("user_id", u.ID)
	_ = c.st.SetMeta("session_display_name", u.DisplayName)
	_ = c.st.SetMeta("session_email", u.Email)
	_ = base
}

// State mengembalikan status sesi saat ini tanpa token.
func (c *Client) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	auth := c.refresh != ""
	if auth && c.userID == "" {
		c.userID, _ = metaValue(c.st, "user_id")
		c.userName, _ = metaValue(c.st, "session_display_name")
		c.userEmail, _ = metaValue(c.st, "session_email")
	}
	return State{
		Authenticated: auth,
		UserID:        c.userID,
		DisplayName:   c.userName,
		Email:         c.userEmail,
		BaseURL:       c.baseURL,
	}
}

func metaValue(st *store.Store, key string) (string, error) {
	return st.GetMeta(key)
}

// Load memulihkan sesi dari secure storage lalu mencoba refresh.
func (c *Client) Load(ctx context.Context) (State, error) {
	token := c.loadRefresh()
	if token == "" {
		return c.State(), nil
	}
	c.mu.Lock()
	if c.userID == "" {
		c.userID, _ = c.st.GetMeta("user_id")
		c.userName, _ = c.st.GetMeta("session_display_name")
		c.userEmail, _ = c.st.GetMeta("session_email")
	}
	c.mu.Unlock()
	if err := c.Refresh(ctx); err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.HTTPStatus == http.StatusUnauthorized {
			c.Clear()
			return c.State(), nil
		}
		// Offline tetap memakai identitas tersimpan. Sync akan mencoba refresh lagi.
		if c.loadRefresh() == "" {
			return c.State(), nil
		}
	}
	return c.State(), nil
}

// DeviceID membuat atau membaca UUID perangkat.
func (c *Client) DeviceID() (string, error) {
	id, err := c.st.GetMeta("device_id")
	if err != nil {
		return "", err
	}
	if id == "" {
		id = domain.NewID()
		if err := c.st.SetMeta("device_id", id); err != nil {
			return "", err
		}
	}
	return id, nil
}

func (c *Client) device() Device {
	id, _ := c.DeviceID()
	name, _ := os.Hostname()
	if name == "" {
		name = "Perangkat MedHabit"
	}
	return Device{ID: id, Name: name, Platform: runtime.GOOS}
}

type envelope struct {
	Data  json.RawMessage `json:"data"`
	Error *APIError       `json:"error"`
}

func (c *Client) rawRequest(ctx context.Context, method, path string, body any, bearer string) (int, json.RawMessage, error) {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(b)
	}
	base := c.BaseURL()
	req, err := http.NewRequestWithContext(ctx, method, base+path, reader)
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return res.StatusCode, nil, err
	}
	if res.StatusCode == http.StatusNoContent {
		return res.StatusCode, nil, nil
	}
	var env envelope
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &env); err != nil {
			return res.StatusCode, nil, fmt.Errorf("respons server tidak valid")
		}
	}
	if env.Error != nil {
		env.Error.HTTPStatus = res.StatusCode
		return res.StatusCode, nil, env.Error
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return res.StatusCode, nil, &APIError{Code: "HTTP_ERROR", Message: "server mengembalikan status tidak sukses", HTTPStatus: res.StatusCode}
	}
	return res.StatusCode, env.Data, nil
}

func (c *Client) accessTokenLocked() string { return c.access }

func (c *Client) currentAccess() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.accessTokenLocked()
}

// Refresh menukar refresh token dengan token akses baru.
func (c *Client) Refresh(ctx context.Context) error {
	refresh := c.loadRefresh()
	if refresh == "" {
		return ErrSessionExpired
	}
	status, data, err := c.rawRequest(ctx, http.MethodPost, "/api/v1/auth/refresh",
		map[string]string{"refresh_token": refresh}, "")
	if err != nil {
		if status == http.StatusUnauthorized {
			var apiErr *APIError
			if errors.As(err, &apiErr) {
				apiErr.HTTPStatus = status
				c.clearTokens()
				return apiErr
			}
			c.clearTokens()
			return ErrSessionExpired
		}
		return err
	}
	var result authResult
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("respons refresh tidak valid")
	}
	c.mu.Lock()
	c.access = result.AccessToken
	c.mu.Unlock()
	if err := c.saveRefresh(result.RefreshToken); err != nil {
		return err
	}
	c.setUser(result.User)
	return nil
}

// Do memanggil endpoint terautentikasi dan mengisi out dari data respons.
func (c *Client) Do(ctx context.Context, method, path string, body any, out any) error {
	for attempt := 0; attempt < 2; attempt++ {
		token := c.currentAccess()
		if token == "" {
			if err := c.Refresh(ctx); err != nil {
				return err
			}
			token = c.currentAccess()
		}
		status, data, err := c.rawRequest(ctx, method, path, body, token)
		if err != nil {
			var apiErr *APIError
			if status == http.StatusUnauthorized && attempt == 0 && errors.As(err, &apiErr) {
				if err := c.Refresh(ctx); err != nil {
					return err
				}
				continue
			}
			return err
		}
		if out != nil && len(data) > 0 {
			if err := json.Unmarshal(data, out); err != nil {
				return fmt.Errorf("respons server tidak dapat dibaca")
			}
		}
		return nil
	}
	return ErrSessionExpired
}

func (c *Client) authResult(ctx context.Context, path string, body any) (State, error) {
	_, data, err := c.rawRequest(ctx, http.MethodPost, path, body, "")
	if err != nil {
		return State{}, err
	}
	var result authResult
	if err := json.Unmarshal(data, &result); err != nil {
		return State{}, fmt.Errorf("respons akun tidak valid")
	}
	c.mu.Lock()
	c.access = result.AccessToken
	c.mu.Unlock()
	if err := c.saveRefresh(result.RefreshToken); err != nil {
		c.clearTokens()
		return State{}, err
	}
	c.setUser(result.User)
	return c.State(), nil
}

// Register membuat akun baru.
func (c *Client) Register(ctx context.Context, displayName, email, password string) (State, error) {
	return c.authResult(ctx, "/api/v1/auth/register", map[string]string{
		"display_name": displayName,
		"email":        email,
		"password":     password,
	})
}

// Login masuk ke akun yang sudah ada.
func (c *Client) Login(ctx context.Context, email, password string) (State, error) {
	return c.authResult(ctx, "/api/v1/auth/login", map[string]any{
		"email":    email,
		"password": password,
		"device":   c.device(),
	})
}

// Me membaca profil akun dan pengaturan server.
func (c *Client) Me(ctx context.Context) (MeResult, error) {
	var out MeResult
	if err := c.Do(ctx, http.MethodGet, "/api/v1/me", nil, &out); err != nil {
		return MeResult{}, err
	}
	return out, nil
}

// Logout mencabut sesi di server lalu menghapus token lokal.
func (c *Client) Logout(ctx context.Context) error {
	refresh := c.loadRefresh()
	token := c.currentAccess()
	if refresh != "" || token != "" {
		_, _, _ = c.rawRequest(ctx, http.MethodPost, "/api/v1/auth/logout",
			map[string]string{"refresh_token": refresh}, token)
	}
	c.Clear()
	return nil
}

// PasswordTokenForDebug tidak menganalisis token dan tidak mencatat isinya.
func (c *Client) HasAccessToken() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.access != ""
}

// saveRefreshLocked dipakai test untuk memeriksa rotasi tanpa membaca isi token.
func (c *Client) hasStoredRefresh() bool { return c.loadRefresh() != "" }
