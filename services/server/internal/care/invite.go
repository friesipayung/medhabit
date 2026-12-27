package care

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/friesipayung/medhabit/pkg/domain"
	"github.com/friesipayung/medhabit/services/server/internal/apperr"
)

const (
	inviteCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	inviteCodeLength   = 6
	inviteTokenBytes   = 32
	inviteTTL          = 15 * time.Minute
	inviteMaxPending   = 3
)

// InviteCredential adalah kredensial undangan: kode 6 karakter atau token QR.
type InviteCredential struct {
	Code  string `json:"code"`
	Token string `json:"token"`
}

// InvitePreview adalah informasi aman yang ditampilkan sebelum menerima undangan.
type InvitePreview struct {
	InviteID      string     `json:"invite_id"`
	PatientID     string     `json:"patient_id"`
	PatientName   string     `json:"patient_name"`
	OwnerName     string     `json:"owner_name"`
	OwnerRelation string     `json:"owner_relation"`
	Relation      string     `json:"relation"`
	Role          string     `json:"role"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
}

type rowQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func inviteError(status int, code, message string) *apperr.Error {
	return apperr.New(status, code, message, nil)
}

func normalizeInviteCode(code string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(code)) {
		switch r {
		case ' ', '\t', '\n', '\r', '-':
			continue
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func validInviteCode(code string) bool {
	if len(code) != inviteCodeLength {
		return false
	}
	for _, r := range code {
		if !strings.ContainsRune(inviteCodeAlphabet, r) {
			return false
		}
	}
	return true
}

func newInviteCode() (string, error) {
	var b strings.Builder
	for i := 0; i < inviteCodeLength; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(inviteCodeAlphabet))))
		if err != nil {
			return "", err
		}
		b.WriteByte(inviteCodeAlphabet[n.Int64()])
	}
	return b.String(), nil
}

func newInviteToken() (string, error) {
	raw := make([]byte, inviteTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func hashInviteCode(pepper []byte, code string) string {
	return inviteHMAC(pepper, "code:"+normalizeInviteCode(code))
}

func hashInviteToken(pepper []byte, token string) string {
	return inviteHMAC(pepper, "token:"+strings.TrimSpace(token))
}

func inviteHMAC(pepper []byte, value string) string {
	mac := hmac.New(sha256.New, pepper)
	_, _ = mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

func inviteQRPayload(token string) string {
	return "medhabit://invite?token=" + url.QueryEscape(token)
}

func inverseRelation(relation string) string {
	switch strings.TrimSpace(relation) {
	case "parent":
		return "child"
	case "child":
		return "parent"
	case "self", "spouse", "sibling", "friend", "cadre":
		return strings.TrimSpace(relation)
	default:
		return "other"
	}
}

func (s *Service) ensureInvitePepper() error {
	if len(s.pepper) < 32 {
		return apperr.Internal("konfigurasi undangan belum lengkap")
	}
	return nil
}

func (s *Service) credentialHashes(in InviteCredential) (*string, *string, error) {
	code := normalizeInviteCode(in.Code)
	token := strings.TrimSpace(in.Token)
	if code == "" && token == "" {
		return nil, nil, apperr.Validation("kode atau token undangan wajib diisi")
	}
	var codeHash, tokenHash *string
	if code != "" {
		if validInviteCode(code) {
			v := hashInviteCode(s.pepper, code)
			codeHash = &v
		} else if token == "" {
			return nil, nil, inviteError(http.StatusNotFound, "INVITE_NOT_FOUND", "undangan tidak ditemukan")
		}
	}
	if token != "" {
		v := hashInviteToken(s.pepper, token)
		tokenHash = &v
	}
	return codeHash, tokenHash, nil
}

func (s *Service) getLinkByCredential(ctx context.Context, q rowQuerier,
	codeHash, tokenHash *string, forUpdate bool) (Link, error) {
	query := `SELECT ` + linkColumns + ` FROM care_links cl
		JOIN patients p ON p.id = cl.patient_id
		LEFT JOIN users a ON a.id = cl.caregiver_id
		WHERE cl.deleted_at IS NULL
		  AND (($1::text IS NOT NULL AND cl.invite_code_hash = $1)
		    OR ($2::text IS NOT NULL AND cl.invite_token_hash = $2))`
	if forUpdate {
		query += ` FOR UPDATE OF cl`
	}
	l, err := scanLink(q.QueryRow(ctx, query, codeHash, tokenHash))
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, inviteError(http.StatusNotFound, "INVITE_NOT_FOUND", "undangan tidak ditemukan")
	}
	if err != nil {
		return Link{}, apperr.Internal("gagal membaca undangan")
	}
	return l, nil
}

func (s *Service) checkInviteUsable(ctx context.Context, q rowQuerier, userID string, l Link) error {
	if l.Status != "pending" || l.DeletedAt != nil {
		return inviteError(http.StatusGone, "INVITE_USED", "undangan sudah tidak berlaku")
	}
	if l.InviteExpiresAt != nil && time.Now().After(*l.InviteExpiresAt) {
		return inviteError(http.StatusGone, "INVITE_EXPIRED", "undangan sudah kedaluwarsa")
	}
	if l.patientOwnerID == userID {
		return inviteError(http.StatusBadRequest, "INVITE_SELF", "tidak dapat menerima undangan sendiri")
	}
	if l.InviteEmail != nil && *l.InviteEmail != "" {
		email := userEmail(ctx, q, userID)
		if email == "" || !strings.EqualFold(email, *l.InviteEmail) {
			return apperr.Forbidden("undangan ditujukan untuk email lain")
		}
	}
	return nil
}

// ResolveInvite membaca undangan tanpa mengubah statusnya.
func (s *Service) ResolveInvite(ctx context.Context, userID string, in InviteCredential) (InvitePreview, error) {
	if err := s.ensureInvitePepper(); err != nil {
		return InvitePreview{}, err
	}
	codeHash, tokenHash, err := s.credentialHashes(in)
	if err != nil {
		return InvitePreview{}, err
	}
	l, err := s.getLinkByCredential(ctx, s.pool, codeHash, tokenHash, false)
	if err != nil {
		return InvitePreview{}, err
	}
	if err := s.checkInviteUsable(ctx, s.pool, userID, l); err != nil {
		return InvitePreview{}, err
	}
	return InvitePreview{
		InviteID:      l.ID,
		PatientID:     l.PatientID,
		PatientName:   l.PatientName,
		OwnerName:     userDisplayName(ctx, s.pool, l.patientOwnerID),
		OwnerRelation: inverseRelation(l.patientRelation),
		Relation:      l.Relation,
		Role:          l.Role,
		ExpiresAt:     l.InviteExpiresAt,
	}, nil
}

// AcceptInviteCredential menerima undangan berdasarkan kode atau token QR.
func (s *Service) AcceptInviteCredential(ctx context.Context, userID string, in InviteCredential) (Link, error) {
	return s.respondInvite(ctx, userID, in, true)
}

// RejectInviteCredential menolak undangan berdasarkan kode atau token QR.
func (s *Service) RejectInviteCredential(ctx context.Context, userID string, in InviteCredential) (Link, error) {
	return s.respondInvite(ctx, userID, in, false)
}

func (s *Service) respondInvite(ctx context.Context, userID string, in InviteCredential, accept bool) (Link, error) {
	if err := s.ensureInvitePepper(); err != nil {
		return Link{}, err
	}
	codeHash, tokenHash, err := s.credentialHashes(in)
	if err != nil {
		return Link{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Link{}, apperr.Internal("gagal memulai transaksi")
	}
	defer tx.Rollback(ctx)
	l, err := s.getLinkByCredential(ctx, tx, codeHash, tokenHash, true)
	if err != nil {
		return Link{}, err
	}
	if err := s.checkInviteUsable(ctx, tx, userID, l); err != nil {
		return Link{}, err
	}
	if accept {
		var linked bool
		if err := tx.QueryRow(ctx, `SELECT exists(SELECT 1 FROM care_links
			WHERE patient_id = $1 AND caregiver_id = $2 AND status = 'accepted'
			  AND deleted_at IS NULL)`, l.PatientID, userID).Scan(&linked); err != nil {
			return Link{}, apperr.Internal("gagal memeriksa tautan caregiver")
		}
		if linked {
			return Link{}, inviteError(http.StatusConflict, "INVITE_ALREADY_LINKED",
				"pasien ini sudah ditautkan ke akun tersebut")
		}
	}
	beforeRow, err := json.Marshal(l)
	if err != nil {
		return Link{}, apperr.Internal("gagal menyiapkan perubahan")
	}
	status := "rejected"
	action := "care.invite.rejected"
	if accept {
		status = "accepted"
		action = "care.invite.accepted"
	}
	_, err = tx.Exec(ctx, `UPDATE care_links SET status = $2::care_status, caregiver_id = $3,
		decided_at = now(), updated_at = now()
		WHERE id = $1`, l.ID, status, userID)
	if err != nil {
		if pgErrCode(err) == "23505" {
			return Link{}, inviteError(http.StatusConflict, "INVITE_ALREADY_LINKED",
				"pasien ini sudah ditautkan ke akun tersebut")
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
	if err := auditInvite(ctx, tx, userID, action, l.ID, l.PatientID, beforeRow, row); err != nil {
		return Link{}, apperr.Internal("gagal mencatat audit")
	}
	if err := tx.Commit(ctx); err != nil {
		return Link{}, apperr.Internal("gagal menyimpan undangan")
	}
	return updated, nil
}

func auditInvite(ctx context.Context, tx pgx.Tx, actorID, action, linkID, patientID string,
	before, after []byte) error {
	var beforeArg, afterArg any
	if len(before) > 0 {
		beforeArg = string(before)
	}
	if len(after) > 0 {
		afterArg = string(after)
	}
	_, err := tx.Exec(ctx, `INSERT INTO audit_logs
		(id, actor_id, actor_role, action, entity_type, entity_id, patient_id,
		 before_state, after_state)
		VALUES ($1, $2, 'user', $3, 'care_link', $4, $5, $6::jsonb, $7::jsonb)`,
		domain.NewID(), actorID, action, linkID, patientID, beforeArg, afterArg)
	return err
}

func pgErrConstraint(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.ConstraintName
	}
	return ""
}
