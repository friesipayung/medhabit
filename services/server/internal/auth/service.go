// Package auth berisi aturan akun, sesi, JWT, dan password.
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/syncengine"
)

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// User adalah data akun yang aman dikirim ke client.
type User struct {
	ID          string    `json:"id"`
	DisplayName string    `json:"display_name"`
	Email       string    `json:"email,omitempty"`
	Timezone    string    `json:"timezone"`
	Role        string    `json:"role"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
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

// AuthResult adalah respons register/login/refresh.
type AuthResult struct {
	User         User   `json:"user"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// Device adalah perangkat yang dikirim saat login.
type Device struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
}

// UpdateMeInput adalah field yang boleh diubah lewat PATCH /me.
type UpdateMeInput struct {
	DisplayName *string
	Timezone    *string
}

// Service mengurus operasi akun terhadap PostgreSQL.
type Service struct {
	pool  *pgxpool.Pool
	token *TokenManager
}

// NewService membuat service auth.
func NewService(pool *pgxpool.Pool, jwtSecret string) *Service {
	return &Service{pool: pool, token: NewTokenManager(jwtSecret)}
}

// TokenManager mengembalikan token manager untuk middleware.
func (s *Service) TokenManager() *TokenManager { return s.token }

type dbtx interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Register membuat akun, profil diri, pengaturan, dan sesi pertama.
func (s *Service) Register(ctx context.Context, displayName, email, password string) (AuthResult, error) {
	displayName = strings.TrimSpace(displayName)
	email = normalizeEmail(email)
	if displayName == "" || utf8.RuneCountInString(displayName) > 100 {
		return AuthResult{}, apperr.Validation("nama tampilan wajib diisi (maksimal 100 karakter)")
	}
	if !emailPattern.MatchString(email) || len(email) > 254 {
		return AuthResult{}, apperr.Validation("format email tidak valid")
	}
	if utf8.RuneCountInString(password) < 8 {
		return AuthResult{}, apperr.Validation("kata sandi minimal 8 karakter")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return AuthResult{}, err
	}
	userID := domain.NewID()
	rawRefresh, refreshHash, err := NewRefreshToken()
	if err != nil {
		return AuthResult{}, err
	}
	sessionID := domain.NewID()
	now := time.Now()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AuthResult{}, err
	}
	defer tx.Rollback(ctx)

	txExec := func(sql string, args ...any) error {
		_, err := tx.Exec(ctx, sql, args...)
		return err
	}
	if err := txExec(`INSERT INTO users (id, display_name) VALUES ($1, $2)`, userID, displayName); err != nil {
		return AuthResult{}, mapDBError(err)
	}
	if err := txExec(`INSERT INTO identities (id, user_id, provider, subject, email, password_hash)
		VALUES ($1, $2, 'password', $3, $4, $5)`, domain.NewID(), userID, userID, email, hash); err != nil {
		return AuthResult{}, mapDBError(err)
	}
	if err := txExec(`INSERT INTO patients (id, account_id, display_name, relation, is_self)
		VALUES ($1, $2, $3, 'self', true)`, userID, userID, displayName); err != nil {
		return AuthResult{}, mapDBError(err)
	}
	if err := txExec(`INSERT INTO settings (id) VALUES ($1)`, userID); err != nil {
		return AuthResult{}, mapDBError(err)
	}
	if err := txExec(`INSERT INTO user_sync_state (user_id) VALUES ($1)`, userID); err != nil {
		return AuthResult{}, mapDBError(err)
	}
	if err := s.recordBootstrapChanges(ctx, tx, userID); err != nil {
		return AuthResult{}, err
	}
	if err := txExec(`INSERT INTO sessions (id, user_id, client, refresh_hash, refresh_expires_at)
		VALUES ($1, $2, 'mobile', $3, $4)`, sessionID, userID, refreshHash, now.Add(refreshTokenTTL)); err != nil {
		return AuthResult{}, mapDBError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return AuthResult{}, err
	}

	access, err := s.token.SignAccess(userID, sessionID, "user")
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{
		User: User{ID: userID, DisplayName: displayName, Email: email, Timezone: "Asia/Jakarta",
			Role: "user", IsActive: true, CreatedAt: now},
		AccessToken: access, RefreshToken: rawRefresh, ExpiresIn: int(accessTokenTTL.Seconds()),
	}, nil
}

// Login memverifikasi password dan membuat sesi baru.
func (s *Service) Login(ctx context.Context, email, password string, device *Device) (AuthResult, error) {
	email = normalizeEmail(email)
	var (
		userID, hash, displayName, timezone, role, storedEmail string
		isActive                                               bool
		createdAt                                              time.Time
	)
	err := s.pool.QueryRow(ctx, `SELECT i.user_id, i.password_hash, i.email::text, u.display_name,
			u.timezone, u.role::text, u.is_active, u.created_at
		FROM identities i JOIN users u ON u.id = i.user_id
		WHERE i.provider = 'password' AND i.email = $1 AND u.deleted_at IS NULL`, email).
		Scan(&userID, &hash, &storedEmail, &displayName, &timezone, &role, &isActive, &createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthResult{}, apperr.Unauthenticated("email atau kata sandi salah")
		}
		return AuthResult{}, err
	}
	if !VerifyPassword(password, hash) || !isActive {
		return AuthResult{}, apperr.Unauthenticated("email atau kata sandi salah")
	}

	deviceID, err := s.upsertDevice(ctx, userID, device)
	if err != nil {
		return AuthResult{}, err
	}
	rawRefresh, refreshHash, err := NewRefreshToken()
	if err != nil {
		return AuthResult{}, err
	}
	sessionID := domain.NewID()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AuthResult{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE users SET last_login_at = now() WHERE id = $1`, userID); err != nil {
		return AuthResult{}, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO sessions (id, user_id, client, device_id, refresh_hash, refresh_expires_at)
		VALUES ($1, $2, 'mobile', $3, $4, $5)`,
		sessionID, userID, deviceID, refreshHash, time.Now().Add(refreshTokenTTL)); err != nil {
		return AuthResult{}, mapDBError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return AuthResult{}, err
	}
	access, err := s.token.SignAccess(userID, sessionID, role)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{
		User: User{ID: userID, DisplayName: displayName, Email: storedEmail, Timezone: timezone,
			Role: role, IsActive: isActive, CreatedAt: createdAt},
		AccessToken: access, RefreshToken: rawRefresh, ExpiresIn: int(accessTokenTTL.Seconds()),
	}, nil
}

// Refresh merotasi refresh token. Pemakaian ulang token lama mencabut semua sesi.
func (s *Service) Refresh(ctx context.Context, rawRefresh string) (AuthResult, error) {
	if strings.TrimSpace(rawRefresh) == "" {
		return AuthResult{}, apperr.Unauthenticated("refresh token tidak valid")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AuthResult{}, err
	}
	defer tx.Rollback(ctx)

	var (
		oldID     string
		userID    string
		expiresAt time.Time
		revokedAt *time.Time
	)
	err = tx.QueryRow(ctx, `SELECT id, user_id, refresh_expires_at, revoked_at
		FROM sessions WHERE refresh_hash = $1 FOR UPDATE`, HashRefreshToken(rawRefresh)).
		Scan(&oldID, &userID, &expiresAt, &revokedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthResult{}, apperr.Unauthenticated("refresh token tidak valid")
		}
		return AuthResult{}, err
	}
	if revokedAt != nil {
		if _, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = now()
			WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
			return AuthResult{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return AuthResult{}, err
		}
		return AuthResult{}, apperr.Unauthenticated("sesi sudah dicabut. Silakan masuk kembali")
	}
	if !expiresAt.After(time.Now()) {
		return AuthResult{}, apperr.Unauthenticated("refresh token kedaluwarsa")
	}

	var (
		displayName, timezone, role, storedEmail string
		isActive                                 bool
		createdAt                                time.Time
	)
	err = tx.QueryRow(ctx, `SELECT i.email::text, u.display_name, u.timezone, u.role::text,
			u.is_active, u.created_at
		FROM users u LEFT JOIN identities i ON i.user_id = u.id AND i.provider = 'password'
		WHERE u.id = $1 AND u.deleted_at IS NULL`, userID).
		Scan(&storedEmail, &displayName, &timezone, &role, &isActive, &createdAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthResult{}, apperr.Unauthenticated("akun tidak ditemukan")
		}
		return AuthResult{}, err
	}
	if !isActive {
		return AuthResult{}, apperr.Unauthenticated("akun tidak aktif")
	}
	rawNew, hashNew, err := NewRefreshToken()
	if err != nil {
		return AuthResult{}, err
	}
	newID := domain.NewID()
	if _, err := tx.Exec(ctx, `INSERT INTO sessions (id, user_id, client, device_id, refresh_hash, refresh_expires_at, rotated_from)
		SELECT $1, user_id, client, device_id, $2, $3, id FROM sessions WHERE id = $4`,
		newID, hashNew, time.Now().Add(refreshTokenTTL), oldID); err != nil {
		return AuthResult{}, mapDBError(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = now(), last_used_at = now() WHERE id = $1`, oldID); err != nil {
		return AuthResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return AuthResult{}, err
	}
	access, err := s.token.SignAccess(userID, newID, role)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{
		User: User{ID: userID, DisplayName: displayName, Email: storedEmail, Timezone: timezone,
			Role: role, IsActive: isActive, CreatedAt: createdAt},
		AccessToken: access, RefreshToken: rawNew, ExpiresIn: int(accessTokenTTL.Seconds()),
	}, nil
}

// Logout mencabut sesi berdasarkan refresh token atau id sesi dari bearer.
func (s *Service) Logout(ctx context.Context, userID, sessionID, rawRefresh string) error {
	if strings.TrimSpace(rawRefresh) != "" {
		_, err := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = now()
			WHERE refresh_hash = $1 AND revoked_at IS NULL`, HashRefreshToken(rawRefresh))
		return err
	}
	if sessionID != "" {
		_, err := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = now()
			WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`, sessionID, userID)
		return err
	}
	return apperr.Unauthenticated("sesi tidak ditemukan")
}

// Me mengembalikan user dan pengaturan akun.
func (s *Service) Me(ctx context.Context, userID string) (MeResult, error) {
	var user User
	err := s.pool.QueryRow(ctx, `SELECT u.id, u.display_name, COALESCE(i.email::text, ''),
			u.timezone, u.role::text, u.is_active, u.created_at
		FROM users u LEFT JOIN identities i ON i.user_id = u.id AND i.provider = 'password'
		WHERE u.id = $1 AND u.deleted_at IS NULL`, userID).
		Scan(&user.ID, &user.DisplayName, &user.Email, &user.Timezone, &user.Role, &user.IsActive, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return MeResult{}, apperr.Unauthenticated("sesi tidak valid")
		}
		return MeResult{}, err
	}
	settings := Settings{Timezone: user.Timezone, SnoozeMinutes: json.RawMessage(`[5,10,30]`), RefillReminder: true, Rev: 1}
	err = s.pool.QueryRow(ctx, `SELECT timezone, to_char(quiet_start, 'HH24:MI'), to_char(quiet_end, 'HH24:MI'),
			advance_minutes, snooze_minutes::text, refill_reminder, rev
		FROM settings WHERE id = $1`, userID).
		Scan(&settings.Timezone, &settings.QuietStart, &settings.QuietEnd, &settings.AdvanceMinutes,
			&settings.SnoozeMinutes, &settings.RefillReminder, &settings.Rev)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return MeResult{}, err
	}
	return MeResult{User: user, Settings: settings}, nil
}

// UpdateMe mengubah nama tampilan dan/atau zona waktu akun.
func (s *Service) UpdateMe(ctx context.Context, userID string, in UpdateMeInput) (MeResult, error) {
	var displayName *string
	if in.DisplayName != nil {
		v := strings.TrimSpace(*in.DisplayName)
		if v == "" || utf8.RuneCountInString(v) > 100 {
			return MeResult{}, apperr.Validation("nama tampilan wajib diisi (maksimal 100 karakter)")
		}
		displayName = &v
	}
	var timezone *string
	if in.Timezone != nil {
		v := strings.TrimSpace(*in.Timezone)
		if _, err := time.LoadLocation(v); err != nil {
			return MeResult{}, apperr.Validation("zona waktu tidak valid")
		}
		timezone = &v
	}
	if displayName == nil && timezone == nil {
		return MeResult{}, apperr.Validation("tidak ada perubahan")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return MeResult{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE users SET
			display_name = COALESCE($2, display_name),
			timezone = COALESCE($3, timezone),
			updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`, userID, displayName, timezone); err != nil {
		return MeResult{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE patients SET
			display_name = COALESCE($2, display_name),
			timezone = COALESCE($3, timezone),
			rev = rev + 1,
			updated_at = now()
		WHERE id = $1 AND is_self AND deleted_at IS NULL`, userID, displayName, timezone); err != nil {
		return MeResult{}, err
	}
	if timezone != nil {
		if _, err := tx.Exec(ctx, `UPDATE settings SET timezone = $2, rev = rev + 1, updated_at = now()
			WHERE id = $1`, userID, *timezone); err != nil {
			return MeResult{}, err
		}
	}
	if err := s.recordMeChanges(ctx, tx, userID, timezone != nil); err != nil {
		return MeResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MeResult{}, err
	}
	return s.Me(ctx, userID)
}

// recordBootstrapChanges mencatat profil diri dan settings awal ke feed sync.
func (s *Service) recordBootstrapChanges(ctx context.Context, tx pgx.Tx, userID string) error {
	syncSvc := syncengine.NewService(s.pool)
	for _, entity := range []string{"patient", "settings"} {
		row, err := syncSvc.SnapshotRow(ctx, tx, entity, userID)
		if err != nil {
			return err
		}
		rev, err := rowRev(ctx, tx, entity, userID)
		if err != nil {
			return err
		}
		if _, err := syncengine.RecordChange(ctx, tx, userID, entity, userID, "upsert", &rev, row); err != nil {
			return err
		}
	}
	return nil
}

// recordMeChanges mencatat perubahan profil diri dan settings dari PATCH /me.
func (s *Service) recordMeChanges(ctx context.Context, tx pgx.Tx, userID string, settingsChanged bool) error {
	syncSvc := syncengine.NewService(s.pool)
	patientRow, err := syncSvc.SnapshotRow(ctx, tx, "patient", userID)
	if err != nil {
		return err
	}
	patientRev, err := rowRev(ctx, tx, "patient", userID)
	if err != nil {
		return err
	}
	if _, err := syncengine.RecordChange(ctx, tx, userID, "patient", userID, "upsert", &patientRev, patientRow); err != nil {
		return err
	}
	if settingsChanged {
		settingsRow, err := syncSvc.SnapshotRow(ctx, tx, "settings", userID)
		if err != nil {
			return err
		}
		settingsRev, err := rowRev(ctx, tx, "settings", userID)
		if err != nil {
			return err
		}
		if _, err := syncengine.RecordChange(ctx, tx, userID, "settings", userID, "upsert", &settingsRev, settingsRow); err != nil {
			return err
		}
	}
	return nil
}

func rowRev(ctx context.Context, tx pgx.Tx, entity, id string) (int, error) {
	table := "patients"
	if entity == "settings" {
		table = "settings"
	}
	var rev int
	err := tx.QueryRow(ctx, `SELECT rev FROM `+table+` WHERE id = $1`, id).Scan(&rev)
	return rev, err
}

// ChangePassword memverifikasi password saat ini, mengganti hash, dan mencabut sesi lain.
func (s *Service) ChangePassword(ctx context.Context, userID, currentSessionID, currentPassword, newPassword string) error {
	if utf8.RuneCountInString(newPassword) < 8 {
		return apperr.Validation("kata sandi baru minimal 8 karakter")
	}
	var currentHash string
	err := s.pool.QueryRow(ctx, `SELECT password_hash FROM identities
		WHERE user_id = $1 AND provider = 'password'`, userID).Scan(&currentHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.Validation("akun tidak memiliki kata sandi")
		}
		return err
	}
	if !VerifyPassword(currentPassword, currentHash) {
		return apperr.Validation("kata sandi saat ini salah")
	}
	newHash, err := HashPassword(newPassword)
	if err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `UPDATE identities SET password_hash = $2, updated_at = now()
		WHERE user_id = $1 AND provider = 'password'`, userID, newHash); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = now()
		WHERE user_id = $1 AND revoked_at IS NULL AND id <> $2`, userID, currentSessionID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) upsertDevice(ctx context.Context, userID string, device *Device) (*string, error) {
	if device == nil || strings.TrimSpace(device.ID) == "" {
		if device == nil {
			return nil, nil
		}
		return nil, apperr.Validation("id perangkat wajib diisi")
	}
	if _, err := uuid.Parse(device.ID); err != nil {
		return nil, apperr.Validation("id perangkat tidak valid")
	}
	_, err := s.pool.Exec(ctx, `INSERT INTO devices (id, user_id, name, platform, last_seen_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (user_id, id) DO UPDATE SET
			name = EXCLUDED.name, platform = EXCLUDED.platform, last_seen_at = now()`,
		device.ID, userID, device.Name, device.Platform)
	if err != nil {
		return nil, mapDBError(err)
	}
	id := device.ID
	return &id, nil
}

func normalizeEmail(email string) string {
	email = strings.TrimSpace(email)
	return strings.ToLower(email)
}

func mapDBError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			if strings.Contains(pgErr.ConstraintName, "identities_provider_email_key") {
				return apperr.Conflict("email sudah terdaftar")
			}
			return apperr.Conflict("data sudah ada")
		}
	}
	return err
}

// ValidateEmailFormat dipakai juga oleh test/CLI.
func ValidateEmailFormat(email string) bool {
	addr, err := mail.ParseAddress(strings.TrimSpace(email))
	return err == nil && addr.Address == strings.TrimSpace(email) && emailPattern.MatchString(strings.TrimSpace(email))
}

// CreateAdmin membuat akun admin tanpa sesi. scopes nil berarti admin penuh.
func (s *Service) CreateAdmin(ctx context.Context, displayName, email, password string, scopes []string) (User, error) {
	displayName = strings.TrimSpace(displayName)
	email = normalizeEmail(email)
	if displayName == "" || utf8.RuneCountInString(displayName) > 100 {
		return User{}, apperr.Validation("nama tampilan wajib diisi (maksimal 100 karakter)")
	}
	if !emailPattern.MatchString(email) || len(email) > 254 {
		return User{}, apperr.Validation("format email tidak valid")
	}
	if utf8.RuneCountInString(password) < 8 {
		return User{}, apperr.Validation("kata sandi minimal 8 karakter")
	}
	allowedScopes := map[string]bool{"users": true, "catalog": true, "notifications": true, "reports": true}
	var cleanScopes []string
	for _, scope := range scopes {
		scope = strings.TrimSpace(scope)
		if scope == "" {
			continue
		}
		if !allowedScopes[scope] {
			return User{}, apperr.Validation("scope admin tidak dikenal: " + scope)
		}
		cleanScopes = append(cleanScopes, scope)
	}
	if len(cleanScopes) == 0 {
		cleanScopes = nil
	}
	hash, err := HashPassword(password)
	if err != nil {
		return User{}, err
	}
	userID := domain.NewID()
	now := time.Now()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx)
	txExec := func(sql string, args ...any) error {
		_, err := tx.Exec(ctx, sql, args...)
		return err
	}
	if err := txExec(`INSERT INTO users (id, display_name, role, admin_scope, admin_granted_at)
		VALUES ($1, $2, 'admin', $3, now())`, userID, displayName, cleanScopes); err != nil {
		return User{}, mapDBError(err)
	}
	if err := txExec(`INSERT INTO identities (id, user_id, provider, subject, email, password_hash)
		VALUES ($1, $2, 'password', $3, $4, $5)`, domain.NewID(), userID, userID, email, hash); err != nil {
		return User{}, mapDBError(err)
	}
	if err := txExec(`INSERT INTO patients (id, account_id, display_name, relation, is_self)
		VALUES ($1, $2, $3, 'self', true)`, userID, userID, displayName); err != nil {
		return User{}, mapDBError(err)
	}
	if err := txExec(`INSERT INTO settings (id) VALUES ($1)`, userID); err != nil {
		return User{}, mapDBError(err)
	}
	if err := txExec(`INSERT INTO user_sync_state (user_id) VALUES ($1)`, userID); err != nil {
		return User{}, mapDBError(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return User{}, err
	}
	return User{ID: userID, DisplayName: displayName, Email: email, Timezone: "Asia/Jakarta",
		Role: "admin", IsActive: true, CreatedAt: now}, nil
}
