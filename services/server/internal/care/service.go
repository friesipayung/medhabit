// Package care mengatur akses caregiver: undangan, tautan, pembacaan pasien,
// dan penulisan terbatas sesuai role.
package care

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
	"github.com/friesipayung/medhabit/services/server/internal/patients"
	"github.com/friesipayung/medhabit/services/server/internal/syncengine"
)

// Service mengakses data caregiver.
type Service struct {
	pool *pgxpool.Pool
	sync *syncengine.Service
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, sync: syncengine.NewService(pool)}
}

// Access adalah hasil resolusi hak akses satu user terhadap satu pasien.
type Access struct {
	Patient  patients.Patient
	OwnerID  string
	LinkID   string
	Role     string
	IsOwner  bool
	Timezone string
}

var validRoles = map[string]bool{"viewer": true, "helper": true, "manager": true}

func requireWrite(a Access, roles ...string) error {
	if a.IsOwner {
		return nil
	}
	for _, r := range roles {
		if a.Role == r {
			return nil
		}
	}
	return apperr.Forbidden("role caregiver tidak mengizinkan aksi ini")
}

func (s *Service) loadPatient(ctx context.Context, patientID string) (patients.Patient, string, error) {
	var p patients.Patient
	var ownerID string
	err := s.pool.QueryRow(ctx, `SELECT id, account_id::text, display_name,
		to_char(birth_date, 'YYYY-MM-DD'), sex::text, relation, is_self, timezone, rev,
		created_at, updated_at
		FROM patients WHERE id = $1 AND deleted_at IS NULL`, patientID).
		Scan(&p.ID, &ownerID, &p.DisplayName, &p.BirthDate, &p.Sex, &p.Relation,
			&p.IsSelf, &p.Timezone, &p.Rev, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return patients.Patient{}, "", apperr.NotFound("pasien tidak ditemukan")
	}
	if err != nil {
		return patients.Patient{}, "", apperr.Internal("gagal membaca pasien")
	}
	return p, ownerID, nil
}

func (s *Service) resolveAccess(ctx context.Context, userID, patientID string) (Access, error) {
	p, ownerID, err := s.loadPatient(ctx, patientID)
	if err != nil {
		return Access{}, err
	}
	if ownerID == userID {
		return Access{Patient: p, OwnerID: ownerID, Role: "manager", IsOwner: true, Timezone: p.Timezone}, nil
	}
	var linkID, role string
	err = s.pool.QueryRow(ctx, `SELECT id::text, role::text FROM care_links
		WHERE patient_id = $1 AND caregiver_id = $2 AND status = 'accepted' AND deleted_at IS NULL`,
		patientID, userID).Scan(&linkID, &role)
	if errors.Is(err, pgx.ErrNoRows) {
		// Non-caregiver tetap 404 agar keberadaan pasien tidak bocor.
		return Access{}, apperr.NotFound("pasien tidak ditemukan")
	}
	if err != nil {
		return Access{}, apperr.Internal("gagal membaca tautan caregiver")
	}
	return Access{Patient: p, OwnerID: ownerID, LinkID: linkID, Role: role, Timezone: p.Timezone}, nil
}

// Link adalah tautan caregiver (termasuk undangan pending).
type Link struct {
	ID              string     `json:"id"`
	PatientID       string     `json:"patient_id"`
	PatientName     string     `json:"patient_name,omitempty"`
	CaregiverID     *string    `json:"caregiver_id"`
	InviteEmail     *string    `json:"invite_email"`
	Relation        string     `json:"relation"`
	Role            string     `json:"role"`
	Status          string     `json:"status"`
	InvitedBy       string     `json:"invited_by"`
	InviteExpiresAt *time.Time `json:"invite_expires_at,omitempty"`
	DecidedAt       *time.Time `json:"decided_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
	Direction       string     `json:"direction,omitempty"`
	patientOwnerID  string
}

const linkColumns = `cl.id, cl.patient_id, p.display_name, cl.caregiver_id::text,
	cl.invite_email::text, cl.relation, cl.role::text, cl.status::text,
	cl.invited_by::text, cl.invite_expires_at, cl.decided_at, cl.created_at,
	cl.updated_at, cl.deleted_at, p.account_id::text`

func scanLink(row pgx.Row) (Link, error) {
	var l Link
	err := row.Scan(&l.ID, &l.PatientID, &l.PatientName, &l.CaregiverID, &l.InviteEmail,
		&l.Relation, &l.Role, &l.Status, &l.InvitedBy, &l.InviteExpiresAt, &l.DecidedAt,
		&l.CreatedAt, &l.UpdatedAt, &l.DeletedAt, &l.patientOwnerID)
	return l, err
}

func (s *Service) getLink(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, linkID string) (Link, error) {
	l, err := scanLink(q.QueryRow(ctx, `SELECT `+linkColumns+` FROM care_links cl
		JOIN patients p ON p.id = cl.patient_id WHERE cl.id = $1`, linkID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, apperr.NotFound("tautan caregiver tidak ditemukan")
	}
	if err != nil {
		return Link{}, apperr.Internal("gagal membaca tautan caregiver")
	}
	return l, nil
}

func (s *Service) getLinkByCode(ctx context.Context, tx pgx.Tx, code string) (Link, error) {
	l, err := scanLink(tx.QueryRow(ctx, `SELECT `+linkColumns+` FROM care_links cl
		JOIN patients p ON p.id = cl.patient_id
		WHERE cl.invite_token_hash = $1 AND cl.deleted_at IS NULL FOR UPDATE OF cl`,
		hashInviteCode(code)))
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, apperr.NotFound("undangan tidak ditemukan")
	}
	if err != nil {
		return Link{}, apperr.Internal("gagal membaca undangan")
	}
	return l, nil
}

func hashInviteCode(code string) string {
	sum := sha256.Sum256([]byte(strings.ToUpper(strings.TrimSpace(code))))
	return hex.EncodeToString(sum[:])
}

func newInviteCode() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	var b strings.Builder
	for i := 0; i < 8; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b.WriteByte(alphabet[n.Int64()])
	}
	return b.String(), nil
}

func userEmail(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, userID string) string {
	var email string
	_ = q.QueryRow(ctx, `SELECT coalesce(email::text, '') FROM identities
		WHERE user_id = $1 AND email IS NOT NULL ORDER BY (provider = 'password') DESC, created_at LIMIT 1`,
		userID).Scan(&email)
	return strings.TrimSpace(email)
}

func userIDByEmail(ctx context.Context, tx pgx.Tx, email string) string {
	if strings.TrimSpace(email) == "" {
		return ""
	}
	var id string
	_ = tx.QueryRow(ctx, `SELECT u.id::text FROM users u
		JOIN identities i ON i.user_id = u.id
		WHERE lower(i.email::text) = lower($1) AND u.deleted_at IS NULL
		ORDER BY (i.provider = 'password') DESC LIMIT 1`, strings.TrimSpace(email)).Scan(&id)
	return id
}

func ensureSyncState(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := tx.Exec(ctx, `INSERT INTO user_sync_state (user_id) VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING`, userID)
	return err
}

func (s *Service) linkRow(ctx context.Context, tx pgx.Tx, linkID string) (json.RawMessage, error) {
	l, err := s.getLinkTx(ctx, tx, linkID)
	if err != nil {
		return nil, err
	}
	return json.Marshal(l)
}

func (s *Service) getLinkTx(ctx context.Context, tx pgx.Tx, linkID string) (Link, error) {
	l, err := scanLink(tx.QueryRow(ctx, `SELECT `+linkColumns+` FROM care_links cl
		JOIN patients p ON p.id = cl.patient_id WHERE cl.id = $1`, linkID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, apperr.NotFound("tautan caregiver tidak ditemukan")
	}
	if err != nil {
		return Link{}, apperr.Internal("gagal membaca tautan caregiver")
	}
	return l, nil
}

func (s *Service) fanoutLink(ctx context.Context, tx pgx.Tx, l Link, op string, row json.RawMessage) error {
	recipients := map[string]bool{}
	if l.patientOwnerID != "" {
		recipients[l.patientOwnerID] = true
	}
	if l.CaregiverID != nil && *l.CaregiverID != "" {
		recipients[*l.CaregiverID] = true
	}
	if l.InviteEmail != nil && *l.InviteEmail != "" {
		if id := userIDByEmail(ctx, tx, *l.InviteEmail); id != "" {
			recipients[id] = true
		}
	}
	for userID := range recipients {
		if err := ensureSyncState(ctx, tx, userID); err != nil {
			return err
		}
		if _, err := syncengine.RecordChange(ctx, tx, userID, "care_link", l.ID, op, nil, row); err != nil {
			return err
		}
	}
	return nil
}

// InviteInput adalah data pembuatan undangan caregiver.
type InviteInput struct {
	PatientID string `json:"patient_id"`
	Email     string `json:"email"`
	Relation  string `json:"relation"`
	Role      string `json:"role"`
}

// InviteCreated adalah respons pembuatan undangan (kode hanya dikembalikan sekali).
type InviteCreated struct {
	ID              string    `json:"id"`
	PatientID       string    `json:"patient_id"`
	Code            string    `json:"code"`
	Role            string    `json:"role"`
	Relation        string    `json:"relation"`
	InviteEmail     *string   `json:"invite_email,omitempty"`
	ExpiresAt       time.Time `json:"expires_at"`
	InviteExpiresAt time.Time `json:"invite_expires_at"`
}

// CreateInvite membuat kode undangan 8 karakter untuk pasien milik user.
func (s *Service) CreateInvite(ctx context.Context, userID string, in InviteInput) (InviteCreated, error) {
	patientID := strings.TrimSpace(in.PatientID)
	if _, err := uuid.Parse(patientID); err != nil {
		return InviteCreated{}, apperr.Validation("patient_id harus UUID")
	}
	var ownerID string
	err := s.pool.QueryRow(ctx, `SELECT account_id::text FROM patients
		WHERE id = $1 AND deleted_at IS NULL`, patientID).Scan(&ownerID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && ownerID != userID) {
		return InviteCreated{}, apperr.NotFound("pasien tidak ditemukan")
	}
	if err != nil {
		return InviteCreated{}, apperr.Internal("gagal membaca pasien")
	}
	role := strings.ToLower(strings.TrimSpace(in.Role))
	if role == "" {
		role = "viewer"
	}
	if !validRoles[role] {
		return InviteCreated{}, apperr.Validation("role harus viewer, helper, atau manager")
	}
	relation := strings.TrimSpace(in.Relation)
	if relation == "" {
		relation = "other"
	}
	if len([]rune(relation)) > 40 {
		return InviteCreated{}, apperr.Validation("relation terlalu panjang")
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	var emailPtr *string
	if email != "" {
		if !validEmail(email) {
			return InviteCreated{}, apperr.Validation("format email tidak valid")
		}
		if ownerEmail := userEmail(ctx, s.pool, userID); ownerEmail != "" && strings.EqualFold(ownerEmail, email) {
			return InviteCreated{}, apperr.Validation("tidak dapat mengundang akun sendiri")
		}
		emailPtr = &email
	}
	code, err := newInviteCode()
	if err != nil {
		return InviteCreated{}, apperr.Internal("gagal membuat kode undangan")
	}
	expires := time.Now().Add(7 * 24 * time.Hour)
	id := domain.NewID()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return InviteCreated{}, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO care_links
		(id, patient_id, invite_email, relation, role, status, invited_by, invite_token_hash, invite_expires_at)
		VALUES ($1, $2, $3, $4, $5::care_role, 'pending', $6, $7, $8)`,
		id, patientID, emailPtr, relation, role, userID, hashInviteCode(code), expires)
	if err != nil {
		if pgErrCode(err) == "23505" {
			return InviteCreated{}, apperr.Conflict("undangan pending untuk email ini sudah ada")
		}
		return InviteCreated{}, apperr.Internal("gagal membuat undangan")
	}
	l, err := s.getLinkTx(ctx, tx, id)
	if err != nil {
		return InviteCreated{}, err
	}
	row, err := json.Marshal(l)
	if err != nil {
		return InviteCreated{}, apperr.Internal("gagal menyiapkan perubahan")
	}
	if err := s.fanoutLink(ctx, tx, l, "upsert", row); err != nil {
		return InviteCreated{}, apperr.Internal("gagal mencatat perubahan")
	}
	if err := tx.Commit(ctx); err != nil {
		return InviteCreated{}, apperr.Internal("gagal menyimpan undangan")
	}
	return InviteCreated{ID: id, PatientID: patientID, Code: code, Role: role,
		Relation: relation, InviteEmail: emailPtr, ExpiresAt: expires, InviteExpiresAt: expires}, nil
}

// Invites adalah daftar undangan keluar dan masuk untuk user.
type Invites struct {
	Outgoing []Link `json:"outgoing"`
	Incoming []Link `json:"incoming"`
}

// ListInvites mengembalikan undangan keluar (pemilik) dan masuk (email user).
func (s *Service) ListInvites(ctx context.Context, userID string) (Invites, error) {
	out := Invites{Outgoing: []Link{}, Incoming: []Link{}}
	rows, err := s.pool.Query(ctx, `SELECT `+linkColumns+` FROM care_links cl
		JOIN patients p ON p.id = cl.patient_id
		WHERE cl.invited_by = $1 AND cl.status = 'pending' AND cl.deleted_at IS NULL
		ORDER BY cl.created_at DESC`, userID)
	if err != nil {
		return out, apperr.Internal("gagal membaca undangan keluar")
	}
	for rows.Next() {
		l, err := scanLink(rows)
		if err != nil {
			rows.Close()
			return out, apperr.Internal("gagal membaca undangan")
		}
		l.Direction = "outgoing"
		out.Outgoing = append(out.Outgoing, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, apperr.Internal("gagal membaca undangan keluar")
	}
	email := userEmail(ctx, s.pool, userID)
	if email == "" {
		return out, nil
	}
	rows, err = s.pool.Query(ctx, `SELECT `+linkColumns+` FROM care_links cl
		JOIN patients p ON p.id = cl.patient_id
		WHERE cl.status = 'pending' AND cl.deleted_at IS NULL
		  AND cl.invite_email IS NOT NULL AND lower(cl.invite_email::text) = lower($1)
		  AND p.account_id <> $2
		ORDER BY cl.created_at DESC`, email, userID)
	if err != nil {
		return out, apperr.Internal("gagal membaca undangan masuk")
	}
	defer rows.Close()
	for rows.Next() {
		l, err := scanLink(rows)
		if err != nil {
			return out, apperr.Internal("gagal membaca undangan")
		}
		l.Direction = "incoming"
		out.Incoming = append(out.Incoming, l)
	}
	if err := rows.Err(); err != nil {
		return out, apperr.Internal("gagal membaca undangan masuk")
	}
	return out, nil
}

// AcceptInvite menerima undangan berdasarkan kode 8 karakter.
func (s *Service) AcceptInvite(ctx context.Context, userID, code string) (Link, error) {
	return s.respondInvite(ctx, userID, code, true)
}

// RejectInvite menolak undangan berdasarkan kode 8 karakter.
func (s *Service) RejectInvite(ctx context.Context, userID, code string) (Link, error) {
	return s.respondInvite(ctx, userID, code, false)
}

func (s *Service) respondInvite(ctx context.Context, userID, code string, accept bool) (Link, error) {
	if strings.TrimSpace(code) == "" {
		return Link{}, apperr.Validation("kode undangan wajib diisi")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Link{}, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	l, err := s.getLinkByCode(ctx, tx, code)
	if err != nil {
		return Link{}, err
	}
	if l.Status != "pending" || l.DeletedAt != nil {
		return Link{}, apperr.Conflict("undangan sudah tidak berlaku")
	}
	if l.InviteExpiresAt != nil && time.Now().After(*l.InviteExpiresAt) {
		return Link{}, apperr.New(http.StatusGone, "INVITE_EXPIRED", "undangan sudah kedaluwarsa", nil)
	}
	if l.patientOwnerID == userID {
		return Link{}, apperr.Validation("tidak dapat menerima undangan sendiri")
	}
	if l.InviteEmail != nil && *l.InviteEmail != "" {
		email := userEmail(ctx, tx, userID)
		if email == "" || !strings.EqualFold(email, *l.InviteEmail) {
			return Link{}, apperr.Forbidden("undangan ditujukan untuk email lain")
		}
	}
	status := "rejected"
	if accept {
		status = "accepted"
	}
	_, err = tx.Exec(ctx, `UPDATE care_links SET status = $2::care_status, caregiver_id = $3,
		decided_at = now(), updated_at = now() WHERE id = $1`, l.ID, status, userID)
	if err != nil {
		if pgErrCode(err) == "23505" {
			return Link{}, apperr.Conflict("pasien ini sudah ditautkan ke akun tersebut")
		}
		return Link{}, apperr.Internal("gagal memperbarui undangan")
	}
	updated, err := s.getLinkTx(ctx, tx, l.ID)
	if err != nil {
		return Link{}, err
	}
	row, err := json.Marshal(updated)
	if err != nil {
		return Link{}, apperr.Internal("gagal menyiapkan perubahan")
	}
	if err := s.fanoutLink(ctx, tx, updated, "upsert", row); err != nil {
		return Link{}, apperr.Internal("gagal mencatat perubahan")
	}
	if err := tx.Commit(ctx); err != nil {
		return Link{}, apperr.Internal("gagal menyimpan undangan")
	}
	return updated, nil
}

// ListLinks mengembalikan tautan milik/terkait user.
func (s *Service) ListLinks(ctx context.Context, userID string) ([]Link, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+linkColumns+` FROM care_links cl
		JOIN patients p ON p.id = cl.patient_id
		WHERE cl.deleted_at IS NULL AND p.deleted_at IS NULL
		  AND (p.account_id = $1 OR cl.caregiver_id = $1 OR cl.invited_by = $1)
		ORDER BY cl.created_at DESC`, userID)
	if err != nil {
		return nil, apperr.Internal("gagal membaca tautan caregiver")
	}
	defer rows.Close()
	list := make([]Link, 0)
	for rows.Next() {
		l, err := scanLink(rows)
		if err != nil {
			return nil, apperr.Internal("gagal membaca tautan caregiver")
		}
		list = append(list, l)
	}
	if err := rows.Err(); err != nil {
		return nil, apperr.Internal("gagal membaca tautan caregiver")
	}
	return list, nil
}

// UpdateLinkRole mengubah role tautan; hanya pemilik pasien.
func (s *Service) UpdateLinkRole(ctx context.Context, userID, linkID, role string) (Link, error) {
	role = strings.ToLower(strings.TrimSpace(role))
	if !validRoles[role] {
		return Link{}, apperr.Validation("role harus viewer, helper, atau manager")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Link{}, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	l, err := s.getLinkTx(ctx, tx, linkID)
	if err != nil {
		return Link{}, err
	}
	if l.patientOwnerID != userID {
		return Link{}, apperr.NotFound("tautan caregiver tidak ditemukan")
	}
	if l.DeletedAt != nil || (l.Status != "pending" && l.Status != "accepted") {
		return Link{}, apperr.Conflict("tautan sudah tidak aktif")
	}
	if _, err := tx.Exec(ctx, `UPDATE care_links SET role = $2::care_role, updated_at = now()
		WHERE id = $1`, linkID, role); err != nil {
		return Link{}, apperr.Internal("gagal memperbarui role")
	}
	updated, err := s.getLinkTx(ctx, tx, linkID)
	if err != nil {
		return Link{}, err
	}
	row, err := json.Marshal(updated)
	if err != nil {
		return Link{}, apperr.Internal("gagal menyiapkan perubahan")
	}
	if err := s.fanoutLink(ctx, tx, updated, "upsert", row); err != nil {
		return Link{}, apperr.Internal("gagal mencatat perubahan")
	}
	if err := tx.Commit(ctx); err != nil {
		return Link{}, apperr.Internal("gagal menyimpan perubahan")
	}
	return updated, nil
}

// RevokeLink mencabut tautan; hanya pemilik pasien.
func (s *Service) RevokeLink(ctx context.Context, userID, linkID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	l, err := s.getLinkTx(ctx, tx, linkID)
	if err != nil {
		return err
	}
	if l.patientOwnerID != userID {
		return apperr.NotFound("tautan caregiver tidak ditemukan")
	}
	if l.DeletedAt != nil || l.Status == "revoked" {
		return apperr.NotFound("tautan caregiver tidak ditemukan")
	}
	if _, err := tx.Exec(ctx, `UPDATE care_links SET status = 'revoked', deleted_at = now(),
		updated_at = now() WHERE id = $1`, linkID); err != nil {
		return apperr.Internal("gagal mencabut tautan")
	}
	updated, err := s.getLinkTx(ctx, tx, linkID)
	if err != nil {
		return err
	}
	row, err := json.Marshal(updated)
	if err != nil {
		return apperr.Internal("gagal menyiapkan perubahan")
	}
	if err := s.fanoutLink(ctx, tx, updated, "delete", row); err != nil {
		return apperr.Internal("gagal mencatat perubahan")
	}
	return tx.Commit(ctx)
}

func pgErrCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func validEmail(email string) bool {
	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return false
	}
	if !strings.Contains(parts[1], ".") || strings.ContainsAny(email, " \t\r\n") {
		return false
	}
	return true
}

// isUniqueViolation dipakai modul lain.
func isUniqueViolation(err error) bool { return pgErrCode(err) == "23505" }
