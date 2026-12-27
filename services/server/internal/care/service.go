// Package care mengatur akses caregiver: undangan, tautan, pembacaan pasien,
// dan penulisan terbatas sesuai role.
package care

import (
	"context"
	"encoding/json"
	"errors"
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
	pool   *pgxpool.Pool
	sync   *syncengine.Service
	pepper []byte
}

func NewService(pool *pgxpool.Pool, pepper string) *Service {
	return &Service{pool: pool, sync: syncengine.NewService(pool), pepper: []byte(pepper)}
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
	CaregiverName   string     `json:"caregiver_name,omitempty"`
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
	patientRelation string
}

const linkColumns = `cl.id, cl.patient_id, p.display_name, coalesce(a.display_name,''), cl.caregiver_id::text,
	cl.invite_email::text, cl.relation, cl.role::text, cl.status::text,
	cl.invited_by::text, cl.invite_expires_at, cl.decided_at, cl.created_at,
	cl.updated_at, cl.deleted_at, p.account_id::text, p.relation`

func scanLink(row pgx.Row) (Link, error) {
	var l Link
	err := row.Scan(&l.ID, &l.PatientID, &l.PatientName, &l.CaregiverName, &l.CaregiverID, &l.InviteEmail,
		&l.Relation, &l.Role, &l.Status, &l.InvitedBy, &l.InviteExpiresAt, &l.DecidedAt,
		&l.CreatedAt, &l.UpdatedAt, &l.DeletedAt, &l.patientOwnerID, &l.patientRelation)
	return l, err
}

func (s *Service) getLink(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, linkID string) (Link, error) {
	l, err := scanLink(q.QueryRow(ctx, `SELECT `+linkColumns+` FROM care_links cl
		JOIN patients p ON p.id = cl.patient_id
		LEFT JOIN users a ON a.id = cl.caregiver_id WHERE cl.id = $1`, linkID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, apperr.NotFound("tautan caregiver tidak ditemukan")
	}
	if err != nil {
		return Link{}, apperr.Internal("gagal membaca tautan caregiver")
	}
	return l, nil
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
		JOIN patients p ON p.id = cl.patient_id
		LEFT JOIN users a ON a.id = cl.caregiver_id WHERE cl.id = $1`, linkID))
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

// InviteCreated adalah respons pembuatan undangan (kode dan token hanya dikembalikan sekali).
type InviteCreated struct {
	ID              string    `json:"id"`
	PatientID       string    `json:"patient_id"`
	Code            string    `json:"code"`
	QRPayload       string    `json:"qr_payload"`
	Role            string    `json:"role"`
	Relation        string    `json:"relation"`
	InviteEmail     *string   `json:"invite_email,omitempty"`
	ExpiresAt       time.Time `json:"expires_at"`
	InviteExpiresAt time.Time `json:"invite_expires_at"`
}

// CreateInvite membuat kode 6 karakter dan token QR untuk pasien milik user.
func (s *Service) CreateInvite(ctx context.Context, userID string, in InviteInput) (InviteCreated, error) {
	if err := s.ensureInvitePepper(); err != nil {
		return InviteCreated{}, err
	}
	patientID := strings.TrimSpace(in.PatientID)
	if _, err := uuid.Parse(patientID); err != nil {
		return InviteCreated{}, apperr.Validation("patient_id harus UUID")
	}
	role := strings.ToLower(strings.TrimSpace(in.Role))
	if role == "" {
		role = "helper"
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

	for attempt := 0; attempt < 5; attempt++ {
		code, err := newInviteCode()
		if err != nil {
			return InviteCreated{}, apperr.Internal("gagal membuat kode undangan")
		}
		token, err := newInviteToken()
		if err != nil {
			return InviteCreated{}, apperr.Internal("gagal membuat token undangan")
		}
		expires := time.Now().Add(inviteTTL)
		id := domain.NewID()
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return InviteCreated{}, apperr.Internal("gagal memulai transaksi")
		}
		var ownerID string
		err = tx.QueryRow(ctx, `SELECT account_id::text FROM patients
			WHERE id = $1 AND deleted_at IS NULL FOR UPDATE`, patientID).Scan(&ownerID)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && ownerID != userID) {
			_ = tx.Rollback(ctx)
			return InviteCreated{}, apperr.NotFound("pasien tidak ditemukan")
		}
		if err != nil {
			_ = tx.Rollback(ctx)
			return InviteCreated{}, apperr.Internal("gagal membaca pasien")
		}
		var pending int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM care_links
			WHERE patient_id = $1 AND status = 'pending' AND deleted_at IS NULL`,
			patientID).Scan(&pending); err != nil {
			_ = tx.Rollback(ctx)
			return InviteCreated{}, apperr.Internal("gagal menghitung undangan")
		}
		if pending >= inviteMaxPending {
			_ = tx.Rollback(ctx)
			return InviteCreated{}, inviteError(http.StatusConflict, "INVITE_LIMIT",
				"maksimal 3 undangan pending untuk pasien ini")
		}
		_, err = tx.Exec(ctx, `INSERT INTO care_links
			(id, patient_id, invite_email, relation, role, status, invited_by,
			 invite_token_hash, invite_code_hash, invite_expires_at)
			VALUES ($1, $2, $3, $4, $5::care_role, 'pending', $6, $7, $8, $9)`,
			id, patientID, emailPtr, relation, role, userID,
			hashInviteToken(s.pepper, token), hashInviteCode(s.pepper, code), expires)
		if err != nil {
			if pgErrCode(err) == "23505" {
				constraint := pgErrConstraint(err)
				_ = tx.Rollback(ctx)
				switch constraint {
				case "care_links_one_pending_invite_idx":
					return InviteCreated{}, apperr.Conflict("undangan pending untuk email ini sudah ada")
				case "care_links_invite_code_hash_idx", "care_links_invite_token_hash_idx":
					continue
				default:
					return InviteCreated{}, apperr.Internal("gagal membuat undangan")
				}
			}
			_ = tx.Rollback(ctx)
			return InviteCreated{}, apperr.Internal("gagal membuat undangan")
		}
		l, err := s.getLinkTx(ctx, tx, id)
		if err != nil {
			_ = tx.Rollback(ctx)
			return InviteCreated{}, err
		}
		row, err := json.Marshal(l)
		if err != nil {
			_ = tx.Rollback(ctx)
			return InviteCreated{}, apperr.Internal("gagal menyiapkan perubahan")
		}
		if err := s.fanoutLink(ctx, tx, l, "upsert", row); err != nil {
			_ = tx.Rollback(ctx)
			return InviteCreated{}, apperr.Internal("gagal mencatat perubahan")
		}
		if err := auditInvite(ctx, tx, userID, "care.invite.created", l.ID, l.PatientID, nil, row); err != nil {
			_ = tx.Rollback(ctx)
			return InviteCreated{}, apperr.Internal("gagal mencatat audit")
		}
		if err := tx.Commit(ctx); err != nil {
			return InviteCreated{}, apperr.Internal("gagal menyimpan undangan")
		}
		return InviteCreated{ID: id, PatientID: patientID, Code: code, QRPayload: inviteQRPayload(token),
			Role: role, Relation: relation, InviteEmail: emailPtr, ExpiresAt: expires,
			InviteExpiresAt: expires}, nil
	}
	return InviteCreated{}, apperr.Internal("gagal membuat kode undangan unik")
}

// Invites adalah daftar undangan keluar dan masuk untuk user.
type Invites struct {
	Outgoing []Link `json:"outgoing"`
	Incoming []Link `json:"incoming"`
}

// ListInvites mengembalikan undangan keluar yang masih pending. Undangan masuk
// tidak lagi diisi dari email, field Incoming dipertahankan untuk kompatibilitas.
func (s *Service) ListInvites(ctx context.Context, userID string) (Invites, error) {
	out := Invites{Outgoing: []Link{}, Incoming: []Link{}}
	rows, err := s.pool.Query(ctx, `SELECT `+linkColumns+` FROM care_links cl
		JOIN patients p ON p.id = cl.patient_id
		LEFT JOIN users a ON a.id = cl.caregiver_id
		WHERE cl.invited_by = $1 AND cl.status = 'pending' AND cl.deleted_at IS NULL
		ORDER BY cl.created_at DESC`, userID)
	if err != nil {
		return out, apperr.Internal("gagal membaca undangan keluar")
	}
	defer rows.Close()
	for rows.Next() {
		l, err := scanLink(rows)
		if err != nil {
			return out, apperr.Internal("gagal membaca undangan")
		}
		l.Direction = "outgoing"
		out.Outgoing = append(out.Outgoing, l)
	}
	if err := rows.Err(); err != nil {
		return out, apperr.Internal("gagal membaca undangan keluar")
	}
	return out, nil
}

// AcceptInvite menerima undangan berdasarkan kode 6 karakter.
func (s *Service) AcceptInvite(ctx context.Context, userID, code string) (Link, error) {
	return s.AcceptInviteCredential(ctx, userID, InviteCredential{Code: code})
}

// RejectInvite menolak undangan berdasarkan kode 6 karakter.
func (s *Service) RejectInvite(ctx context.Context, userID, code string) (Link, error) {
	return s.RejectInviteCredential(ctx, userID, InviteCredential{Code: code})
}

// ListLinks mengembalikan tautan milik/terkait user.
func (s *Service) ListLinks(ctx context.Context, userID string) ([]Link, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+linkColumns+` FROM care_links cl
		JOIN patients p ON p.id = cl.patient_id
		LEFT JOIN users a ON a.id = cl.caregiver_id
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
	beforeRow, err := json.Marshal(l)
	if err != nil {
		return Link{}, apperr.Internal("gagal menyiapkan perubahan")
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
	if err := auditInvite(ctx, tx, userID, "care.link.role_changed", l.ID, l.PatientID,
		beforeRow, row); err != nil {
		return Link{}, apperr.Internal("gagal mencatat audit")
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
	beforeRow, err := json.Marshal(l)
	if err != nil {
		return apperr.Internal("gagal menyiapkan perubahan")
	}
	if _, err := tx.Exec(ctx, `UPDATE care_links SET status = 'revoked', deleted_at = now(),
		updated_at = now(), invite_code_hash = NULL, invite_token_hash = NULL
		WHERE id = $1`, linkID); err != nil {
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
	if err := auditInvite(ctx, tx, userID, "care.invite.revoked", l.ID, l.PatientID,
		beforeRow, row); err != nil {
		return apperr.Internal("gagal mencatat audit")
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
