-- +goose Up
ALTER TABLE care_links ADD COLUMN invite_code_hash text NULL;

CREATE UNIQUE INDEX care_links_invite_code_hash_idx
    ON care_links (invite_code_hash) WHERE invite_code_hash IS NOT NULL;

-- Undangan lama memakai kode 8 karakter tanpa pepper. Tutup agar tidak bisa
-- ditebus dengan format baru. Pemilik dapat membuat undangan baru.
UPDATE care_links
SET status = 'rejected', decided_at = now(), updated_at = now(), invite_token_hash = NULL
WHERE status = 'pending' AND deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS care_links_invite_code_hash_idx;
ALTER TABLE care_links DROP COLUMN IF EXISTS invite_code_hash;
