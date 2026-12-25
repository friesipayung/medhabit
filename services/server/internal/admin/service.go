// Package admin menyediakan operasi super admin: autentikasi sesi admin,
// manajemen user, katalog preset, statistik, dan audit.
package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/auth"
)

// Service mengakses data admin.
type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// User adalah user yang dilihat admin (tanpa data obat/log).
type User struct {
	ID          string     `json:"id"`
	DisplayName string     `json:"display_name"`
	Email       string     `json:"email"`
	Role        string     `json:"role"`
	AdminScope  []string   `json:"admin_scope"`
	IsActive    bool       `json:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// Actor adalah admin yang melakukan aksi.
type Actor struct {
	ID    string
	Role  string
	Scope []string
}

// Can reports whether actor has scope; empty scope means full.
func (a Actor) Can(scope string) bool {
	if len(a.Scope) == 0 {
		return true
	}
	for _, s := range a.Scope {
		if s == scope {
			return true
		}
	}
	return false
}

// CanAny reports whether actor has at least one of scopes.
func (a Actor) CanAny(scopes ...string) bool {
	for _, s := range scopes {
		if a.Can(s) {
			return true
		}
	}
	return false
}

// LoginResult adalah hasil login/refresh admin.
type LoginResult struct {
	User         User
	SessionID    string
	RefreshToken string
}

func scanUser(row pgx.Row) (User, string, error) {
	var u User
	var passwordHash string
	err := row.Scan(&u.ID, &u.DisplayName, &u.Email, &u.Role, &u.AdminScope,
		&u.IsActive, &u.LastLoginAt, &u.CreatedAt, &passwordHash)
	return u, passwordHash, err
}

// Login memverifikasi password admin dan membuat sesi admin.
func (s *Service) Login(ctx context.Context, email, password string) (LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return LoginResult{}, apperr.Validation("email dan password wajib diisi")
	}
	var u User
	var passwordHash string
	var deletedAt *time.Time
	err := s.pool.QueryRow(ctx, `SELECT u.id::text, u.display_name, coalesce(i.email::text, ''),
		u.role::text, u.admin_scope, u.is_active, u.last_login_at, u.created_at,
		coalesce(i.password_hash, ''), u.deleted_at
		FROM identities i JOIN users u ON u.id = i.user_id
		WHERE i.provider = 'password' AND i.email = $1`, email).
		Scan(&u.ID, &u.DisplayName, &u.Email, &u.Role, &u.AdminScope, &u.IsActive,
			&u.LastLoginAt, &u.CreatedAt, &passwordHash, &deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return LoginResult{}, apperr.Unauthenticated("email atau password salah")
	}
	if err != nil {
		return LoginResult{}, apperr.Internal("gagal membaca akun admin")
	}
	if !auth.VerifyPassword(password, passwordHash) {
		return LoginResult{}, apperr.Unauthenticated("email atau password salah")
	}
	if deletedAt != nil || !u.IsActive {
		return LoginResult{}, apperr.Unauthenticated("akun tidak aktif")
	}
	if u.Role != "admin" {
		return LoginResult{}, apperr.Forbidden("akun bukan admin")
	}
	refresh, hash, err := auth.NewRefreshToken()
	if err != nil {
		return LoginResult{}, apperr.Internal("gagal membuat sesi admin")
	}
	sessionID := domain.NewID()
	expires := time.Now().Add(7 * 24 * time.Hour)
	if _, err := s.pool.Exec(ctx, `INSERT INTO sessions
		(id, user_id, client, refresh_hash, refresh_expires_at) VALUES ($1, $2, 'admin', $3, $4)`,
		sessionID, u.ID, hash, expires); err != nil {
		return LoginResult{}, apperr.Internal("gagal membuat sesi admin")
	}
	if _, err := s.pool.Exec(ctx, `UPDATE users SET last_login_at = now() WHERE id = $1`, u.ID); err != nil {
		return LoginResult{}, apperr.Internal("gagal memperbarui login admin")
	}
	if err := s.writeAudit(ctx, s.pool, Actor{ID: u.ID, Role: u.Role, Scope: u.AdminScope},
		"admin.login", "session", &sessionID, nil, nil, "login admin"); err != nil {
		return LoginResult{}, apperr.Internal("gagal mencatat audit login")
	}
	return LoginResult{User: u, SessionID: sessionID, RefreshToken: refresh}, nil
}

// Refresh merotasi refresh token sesi admin.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (LoginResult, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return LoginResult{}, apperr.Unauthenticated("refresh token diperlukan")
	}
	var sessionID, userID string
	var expires time.Time
	var revoked *time.Time
	err := s.pool.QueryRow(ctx, `SELECT id::text, user_id::text, refresh_expires_at, revoked_at
		FROM sessions WHERE client = 'admin' AND refresh_hash = $1`,
		auth.HashRefreshToken(refreshToken)).Scan(&sessionID, &userID, &expires, &revoked)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (revoked != nil || time.Now().After(expires))) {
		return LoginResult{}, apperr.Unauthenticated("sesi admin tidak valid")
	}
	if err != nil {
		return LoginResult{}, apperr.Internal("gagal membaca sesi admin")
	}
	u, err := s.getAdminByID(ctx, userID)
	if err != nil {
		return LoginResult{}, err
	}
	refresh, hash, err := auth.NewRefreshToken()
	if err != nil {
		return LoginResult{}, apperr.Internal("gagal membuat token admin")
	}
	newExpires := time.Now().Add(7 * 24 * time.Hour)
	if _, err := s.pool.Exec(ctx, `UPDATE sessions SET refresh_hash = $2, refresh_expires_at = $3,
		last_used_at = now() WHERE id = $1`, sessionID, hash, newExpires); err != nil {
		return LoginResult{}, apperr.Internal("gagal merotasi sesi admin")
	}
	return LoginResult{User: u, SessionID: sessionID, RefreshToken: refresh}, nil
}

// Logout mencabut sesi admin.
func (s *Service) Logout(ctx context.Context, sessionID, refreshToken string) error {
	if sessionID != "" {
		if _, err := uuid.Parse(sessionID); err == nil {
			if _, err := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = now()
				WHERE id = $1 AND client = 'admin' AND revoked_at IS NULL`, sessionID); err != nil {
				return apperr.Internal("gagal mencabut sesi admin")
			}
		}
	}
	if refreshToken != "" {
		if _, err := s.pool.Exec(ctx, `UPDATE sessions SET revoked_at = now()
			WHERE client = 'admin' AND refresh_hash = $1 AND revoked_at IS NULL`,
			auth.HashRefreshToken(refreshToken)); err != nil {
			return apperr.Internal("gagal mencabut sesi admin")
		}
	}
	return nil
}

// SessionActive memastikan sesi admin masih berlaku.
func (s *Service) SessionActive(ctx context.Context, sessionID string) (bool, error) {
	if _, err := uuid.Parse(sessionID); err != nil {
		return false, nil
	}
	var active bool
	err := s.pool.QueryRow(ctx, `SELECT exists(SELECT 1 FROM sessions
		WHERE id = $1 AND client = 'admin' AND revoked_at IS NULL AND refresh_expires_at > now())`,
		sessionID).Scan(&active)
	return active, err
}

func (s *Service) getAdminByID(ctx context.Context, userID string) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `SELECT u.id::text, u.display_name,
		coalesce((SELECT email::text FROM identities WHERE user_id = u.id AND email IS NOT NULL
			ORDER BY (provider = 'password') DESC, created_at LIMIT 1), ''),
		u.role::text, u.admin_scope, u.is_active, u.last_login_at, u.created_at
		FROM users u WHERE u.id = $1 AND u.deleted_at IS NULL AND u.is_active AND u.role = 'admin'`, userID).
		Scan(&u.ID, &u.DisplayName, &u.Email, &u.Role, &u.AdminScope, &u.IsActive, &u.LastLoginAt, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, apperr.Unauthenticated("akun admin tidak aktif")
	}
	if err != nil {
		return User{}, apperr.Internal("gagal membaca akun admin")
	}
	return u, nil
}

// Authenticate memeriksa user admin aktif dan sesi admin.
func (s *Service) Authenticate(ctx context.Context, userID, sessionID string) (User, error) {
	active, err := s.SessionActive(ctx, sessionID)
	if err != nil {
		return User{}, apperr.Internal("gagal memeriksa sesi admin")
	}
	if !active {
		return User{}, apperr.Unauthenticated("sesi admin tidak berlaku")
	}
	return s.getAdminByID(ctx, userID)
}

// Stats adalah agregat dashboard admin.
type Stats struct {
	UsersTotal        int64 `json:"users_total"`
	UsersActive       int64 `json:"users_active"`
	MedicationsActive int64 `json:"medications_active"`
	SyncPending       int64 `json:"sync_pending"`
}

// GetStats mengembalikan agregat tanpa data individual.
func (s *Service) GetStats(ctx context.Context) (Stats, error) {
	var st Stats
	err := s.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM users WHERE deleted_at IS NULL),
		(SELECT count(*) FROM users WHERE deleted_at IS NULL AND is_active),
		(SELECT count(*) FROM medications WHERE deleted_at IS NULL AND is_active),
		0`).Scan(&st.UsersTotal, &st.UsersActive, &st.MedicationsActive, &st.SyncPending)
	if err != nil {
		return st, apperr.Internal("gagal membaca statistik")
	}
	return st, nil
}

// UserList adalah hasil daftar user admin.
type UserList struct {
	Users    []User `json:"users"`
	Total    int64  `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}

func pageValues(page int) (int, int) {
	if page < 1 {
		page = 1
	}
	return page, 25
}

// ListUsers menampilkan user dengan filter search/status/role.
func (s *Service) ListUsers(ctx context.Context, search, status, role string, page int) (UserList, error) {
	page, pageSize := pageValues(page)
	where := []string{"u.deleted_at IS NULL"}
	args := []any{}
	next := func(v any) string {
		args = append(args, v)
		return "$" + itoa(len(args))
	}
	search = strings.TrimSpace(search)
	if search != "" {
		p1 := next(search)
		p2 := next(search)
		where = append(where, fmt.Sprintf("(u.display_name ILIKE '%%' || %s || '%%' OR EXISTS (SELECT 1 FROM identities i2 WHERE i2.user_id = u.id AND i2.email::text ILIKE '%%' || %s || '%%'))", p1, p2))
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if status == "active" {
		where = append(where, "u.is_active = true")
	} else if status == "inactive" {
		where = append(where, "u.is_active = false")
	} else if status != "" {
		return UserList{}, apperr.Validation("status harus active atau inactive")
	}
	role = strings.ToLower(strings.TrimSpace(role))
	if role == "admin" || role == "user" {
		where = append(where, "u.role::text = "+next(role))
	} else if role != "" {
		return UserList{}, apperr.Validation("role harus admin atau user")
	}
	whereSQL := strings.Join(where, " AND ")
	base := `FROM users u WHERE ` + whereSQL
	var total int64
	if err := s.pool.QueryRow(ctx, `SELECT count(*) `+base, args...).Scan(&total); err != nil {
		return UserList{}, apperr.Internal("gagal menghitung user")
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.pool.Query(ctx, `SELECT u.id::text, u.display_name,
		coalesce((SELECT email::text FROM identities WHERE user_id = u.id AND email IS NOT NULL
			ORDER BY (provider = 'password') DESC, created_at LIMIT 1), ''),
		u.role::text, u.admin_scope, u.is_active, u.last_login_at, u.created_at
		`+base+` ORDER BY u.created_at DESC, u.id LIMIT $`+itoa(len(args)-1)+` OFFSET $`+itoa(len(args)), args...)
	if err != nil {
		return UserList{}, apperr.Internal("gagal membaca user")
	}
	defer rows.Close()
	list := UserList{Users: make([]User, 0), Total: total, Page: page, PageSize: pageSize}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.DisplayName, &u.Email, &u.Role, &u.AdminScope,
			&u.IsActive, &u.LastLoginAt, &u.CreatedAt); err != nil {
			return UserList{}, apperr.Internal("gagal membaca user")
		}
		list.Users = append(list.Users, u)
	}
	if err := rows.Err(); err != nil {
		return UserList{}, apperr.Internal("gagal membaca user")
	}
	return list, nil
}

// Identity adalah ringkasan identitas login user.
type Identity struct {
	Provider      string    `json:"provider"`
	Email         string    `json:"email"`
	EmailVerified bool      `json:"email_verified"`
	CreatedAt     time.Time `json:"created_at"`
}

// UserDetail adalah detail user + identity ringkas.
type UserDetail struct {
	User
	Identities []Identity `json:"identities"`
}

// GetUser mengambil detail satu user.
func (s *Service) GetUser(ctx context.Context, userID string) (UserDetail, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return UserDetail{}, apperr.Validation("user id harus UUID")
	}
	var u User
	err := s.pool.QueryRow(ctx, `SELECT u.id::text, u.display_name,
		coalesce((SELECT email::text FROM identities WHERE user_id = u.id AND email IS NOT NULL
			ORDER BY (provider = 'password') DESC, created_at LIMIT 1), ''),
		u.role::text, u.admin_scope, u.is_active, u.last_login_at, u.created_at
		FROM users u WHERE u.id = $1 AND u.deleted_at IS NULL`, userID).
		Scan(&u.ID, &u.DisplayName, &u.Email, &u.Role, &u.AdminScope, &u.IsActive, &u.LastLoginAt, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return UserDetail{}, apperr.NotFound("user tidak ditemukan")
	}
	if err != nil {
		return UserDetail{}, apperr.Internal("gagal membaca user")
	}
	detail := UserDetail{User: u, Identities: []Identity{}}
	rows, err := s.pool.Query(ctx, `SELECT provider, coalesce(email::text, ''), email_verified, created_at
		FROM identities WHERE user_id = $1 ORDER BY created_at`, userID)
	if err != nil {
		return UserDetail{}, apperr.Internal("gagal membaca identitas user")
	}
	defer rows.Close()
	for rows.Next() {
		var id Identity
		if err := rows.Scan(&id.Provider, &id.Email, &id.EmailVerified, &id.CreatedAt); err != nil {
			return UserDetail{}, apperr.Internal("gagal membaca identitas user")
		}
		detail.Identities = append(detail.Identities, id)
	}
	return detail, nil
}

// UpdateUser mengaktifkan/menonaktifkan user; alasan wajib dan diaudit.
func (s *Service) UpdateUser(ctx context.Context, actor Actor, targetID string, isActive *bool, reason string) (User, error) {
	if _, err := uuid.Parse(targetID); err != nil {
		return User{}, apperr.Validation("user id harus UUID")
	}
	if isActive == nil {
		return User{}, apperr.Validation("is_active wajib diisi")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return User{}, apperr.Validation("reason wajib diisi")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	var before User
	var beforeRaw []byte
	err = tx.QueryRow(ctx, `SELECT u.id::text, u.display_name,
		coalesce((SELECT email::text FROM identities WHERE user_id = u.id AND email IS NOT NULL
			ORDER BY (provider = 'password') DESC, created_at LIMIT 1), ''),
		u.role::text, u.admin_scope, u.is_active, u.last_login_at, u.created_at,
		to_jsonb(u) - 'password_hash'
		FROM users u WHERE u.id = $1 AND u.deleted_at IS NULL FOR UPDATE`, targetID).
		Scan(&before.ID, &before.DisplayName, &before.Email, &before.Role, &before.AdminScope,
			&before.IsActive, &before.LastLoginAt, &before.CreatedAt, &beforeRaw)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, apperr.NotFound("user tidak ditemukan")
	}
	if err != nil {
		return User{}, apperr.Internal("gagal membaca user")
	}
	if targetID == actor.ID && !*isActive {
		return User{}, apperr.Validation("tidak dapat menonaktifkan akun sendiri")
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET is_active = $2, updated_at = now() WHERE id = $1`,
		targetID, *isActive); err != nil {
		return User{}, apperr.Internal("gagal memperbarui user")
	}
	if !*isActive {
		if _, err := tx.Exec(ctx, `UPDATE sessions SET revoked_at = now()
			WHERE user_id = $1 AND revoked_at IS NULL`, targetID); err != nil {
			return User{}, apperr.Internal("gagal mencabut sesi user")
		}
	}
	after, err := s.getAdminUserTx(ctx, tx, targetID)
	if err != nil {
		return User{}, err
	}
	afterRaw, _ := json.Marshal(after)
	beforeState := json.RawMessage(beforeRaw)
	afterState := json.RawMessage(afterRaw)
	action := "user.activate"
	if !*isActive {
		action = "user.deactivate"
	}
	if err := s.writeAuditTx(ctx, tx, actor, action, "user", &targetID, &beforeState, &afterState, reason); err != nil {
		return User{}, apperr.Internal("gagal mencatat audit")
	}
	if err := tx.Commit(ctx); err != nil {
		return User{}, apperr.Internal("gagal menyimpan perubahan user")
	}
	return after, nil
}

func (s *Service) getAdminUserTx(ctx context.Context, tx pgx.Tx, userID string) (User, error) {
	var u User
	err := tx.QueryRow(ctx, `SELECT u.id::text, u.display_name,
		coalesce((SELECT email::text FROM identities WHERE user_id = u.id AND email IS NOT NULL
			ORDER BY (provider = 'password') DESC, created_at LIMIT 1), ''),
		u.role::text, u.admin_scope, u.is_active, u.last_login_at, u.created_at
		FROM users u WHERE u.id = $1 AND u.deleted_at IS NULL`, userID).
		Scan(&u.ID, &u.DisplayName, &u.Email, &u.Role, &u.AdminScope, &u.IsActive, &u.LastLoginAt, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, apperr.NotFound("user tidak ditemukan")
	}
	if err != nil {
		return User{}, apperr.Internal("gagal membaca user")
	}
	return u, nil
}

// AuditEntry adalah satu baris audit.
type AuditEntry struct {
	ID          string          `json:"id"`
	ActorID     string          `json:"actor_id"`
	ActorRole   string          `json:"actor_role"`
	Action      string          `json:"action"`
	EntityType  string          `json:"entity_type"`
	EntityID    *string         `json:"entity_id"`
	PatientID   *string         `json:"patient_id"`
	Reason      *string         `json:"reason"`
	BeforeState json.RawMessage `json:"before_state"`
	AfterState  json.RawMessage `json:"after_state"`
	CreatedAt   time.Time       `json:"created_at"`
}

// AuditList adalah hasil daftar audit.
type AuditList struct {
	Items    []AuditEntry `json:"items"`
	Total    int64        `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
}

// ListAudit menampilkan audit log dengan filter.
func (s *Service) ListAudit(ctx context.Context, actorFilter, action, entity, fromStr, toStr string, page int) (AuditList, error) {
	page, pageSize := pageValues(page)
	where := []string{"true"}
	args := []any{}
	next := func(v any) string {
		args = append(args, v)
		return "$" + itoa(len(args))
	}
	if strings.TrimSpace(actorFilter) != "" {
		if _, err := uuid.Parse(actorFilter); err != nil {
			return AuditList{}, apperr.Validation("actor harus UUID")
		}
		where = append(where, "actor_id = "+next(strings.TrimSpace(actorFilter))+"::uuid")
	}
	if strings.TrimSpace(action) != "" {
		where = append(where, "action = "+next(strings.TrimSpace(action)))
	}
	if strings.TrimSpace(entity) != "" {
		where = append(where, "entity_type = "+next(strings.TrimSpace(entity)))
	}
	if strings.TrimSpace(fromStr) != "" {
		t, err := parseFlexibleTime(fromStr, false)
		if err != nil {
			return AuditList{}, apperr.Validation("from tidak valid")
		}
		where = append(where, "created_at >= "+next(t))
	}
	if strings.TrimSpace(toStr) != "" {
		t, err := parseFlexibleTime(toStr, true)
		if err != nil {
			return AuditList{}, apperr.Validation("to tidak valid")
		}
		where = append(where, "created_at <= "+next(t))
	}
	whereSQL := strings.Join(where, " AND ")
	var total int64
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM audit_logs WHERE `+whereSQL, args...).Scan(&total); err != nil {
		return AuditList{}, apperr.Internal("gagal menghitung audit")
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.pool.Query(ctx, `SELECT id::text, actor_id::text, coalesce(actor_role, ''),
		action, coalesce(entity_type, ''), entity_id::text, patient_id::text, reason,
		before_state, after_state, created_at
		FROM audit_logs WHERE `+whereSQL+` ORDER BY created_at DESC, id DESC
		LIMIT $`+itoa(len(args)-1)+` OFFSET $`+itoa(len(args)), args...)
	if err != nil {
		return AuditList{}, apperr.Internal("gagal membaca audit")
	}
	defer rows.Close()
	out := AuditList{Items: make([]AuditEntry, 0), Total: total, Page: page, PageSize: pageSize}
	for rows.Next() {
		var e AuditEntry
		var before, after []byte
		if err := rows.Scan(&e.ID, &e.ActorID, &e.ActorRole, &e.Action, &e.EntityType,
			&e.EntityID, &e.PatientID, &e.Reason, &before, &after, &e.CreatedAt); err != nil {
			return AuditList{}, apperr.Internal("gagal membaca audit")
		}
		if len(before) > 0 {
			e.BeforeState = before
		}
		if len(after) > 0 {
			e.AfterState = after
		}
		out.Items = append(out.Items, e)
	}
	if err := rows.Err(); err != nil {
		return AuditList{}, apperr.Internal("gagal membaca audit")
	}
	return out, nil
}

type auditExecer interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

// writeAudit menulis audit di luar transaksi.
func (s *Service) writeAudit(ctx context.Context, q auditExecer, actor Actor, action, entityType string, entityID *string, before, after *json.RawMessage, reason string) error {
	return s.insertAudit(ctx, q, actor, action, entityType, entityID, before, after, reason)
}

func (s *Service) writeAuditTx(ctx context.Context, tx pgx.Tx, actor Actor, action, entityType string,
	entityID *string, before, after *json.RawMessage, reason string) error {
	return s.insertAudit(ctx, tx, actor, action, entityType, entityID, before, after, reason)
}

func (s *Service) insertAudit(ctx context.Context, q auditExecer, actor Actor, action, entityType string, entityID *string, before, after *json.RawMessage, reason string) error {
	var beforeArg, afterArg any
	if before != nil {
		beforeArg = []byte(*before)
	}
	if after != nil {
		afterArg = []byte(*after)
	}
	var reasonArg any
	if strings.TrimSpace(reason) != "" {
		reasonArg = strings.TrimSpace(reason)
	}
	_, err := q.Exec(ctx, `INSERT INTO audit_logs
		(id, actor_id, actor_role, action, entity_type, entity_id, reason, before_state, after_state)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		domain.NewID(), actor.ID, actor.Role, action, entityType, entityID, reasonArg, beforeArg, afterArg)
	return err
}

func parseFlexibleTime(raw string, endOfDay bool) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		if endOfDay {
			return t.Add(24*time.Hour - time.Nanosecond), nil
		}
		return t, nil
	}
	return time.Time{}, errors.New("waktu tidak valid")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	if n < 0 {
		return "-" + itoa(-n)
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
