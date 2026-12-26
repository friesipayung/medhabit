#!/usr/bin/env bash
# Siapkan signing key Android yang tetap untuk MedHabit dan simpan sebagai
# GitHub Actions secrets. Script ini tidak pernah mencetak password atau isi
# keystore.
#
# Pemakaian (dari root repo, setelah `gh auth login`):
#   ./scripts/setup-android-signing.sh
#
# Key disimpan di ~/.config/medhabit/android-signing.p12 (mode 600). Jangan
# commit file tersebut ke repo.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

KEY_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/medhabit"
KEYSTORE="$KEY_DIR/android-signing.p12"
PASSFILE="$KEY_DIR/android-signing.pass"
ALIAS="medhabit"

if ! command -v gh >/dev/null 2>&1; then
  echo "gh CLI tidak ditemukan." >&2
  exit 1
fi
if ! command -v keytool >/dev/null 2>&1; then
  echo "keytool tidak ditemukan. Pasang JDK 21 terlebih dahulu." >&2
  exit 1
fi
if ! gh api user --jq .login >/dev/null 2>&1; then
  echo "gh belum login atau token tidak valid. Jalankan 'gh auth login' lalu ulangi." >&2
  exit 1
fi

umask 077
mkdir -p "$KEY_DIR"

if [ ! -f "$KEYSTORE" ]; then
  if [ -f "$PASSFILE" ]; then
    echo "Password ada di $PASSFILE tetapi keystore tidak ditemukan. Hapus password lama atau pulihkan keystore." >&2
    exit 1
  fi
  openssl rand -base64 32 | tr -d '\n' > "$PASSFILE"
  chmod 600 "$PASSFILE"
  PASS="$(cat "$PASSFILE")"
  export STOREPASS="$PASS"
  export KEYPASS="$PASS"
  keytool -genkeypair \
    -keystore "$KEYSTORE" \
    -storetype PKCS12 \
    -alias "$ALIAS" \
    -keyalg RSA \
    -keysize 2048 \
    -validity 10000 \
    -dname "CN=MedHabit Debug, OU=Android, O=MedHabit, L=Jakarta, C=ID" \
    -storepass:env STOREPASS \
    -keypass:env KEYPASS >/dev/null
  chmod 600 "$KEYSTORE"
  echo "Keystore baru dibuat: $KEYSTORE"
else
  if [ ! -f "$PASSFILE" ]; then
    echo "Keystore ada di $KEYSTORE tetapi $PASSFILE tidak ditemukan. Password diperlukan untuk upload secret." >&2
    exit 1
  fi
  PASS="$(cat "$PASSFILE")"
fi

# Pastikan keystore bisa dibaca dan alias ada.
export STOREPASS="$PASS"
if ! keytool -list -keystore "$KEYSTORE" -alias "$ALIAS" -storepass:env STOREPASS >/dev/null 2>&1; then
  echo "Keystore tidak valid atau password/alias tidak cocok." >&2
  exit 1
fi

# Simpan ke empat secrets. Nilai lewat stdin, bukan argumen command.
base64 -w0 "$KEYSTORE" | gh secret set ANDROID_KEYSTORE_BASE64
printf '%s' "$PASS" | gh secret set ANDROID_KEYSTORE_PASSWORD
printf '%s' "$ALIAS" | gh secret set ANDROID_KEY_ALIAS
printf '%s' "$PASS" | gh secret set ANDROID_KEY_PASSWORD

echo "Empat secrets signing berhasil disimpan ke GitHub Actions."
gh secret list --app actions | grep -E '^ANDROID_(KEYSTORE|KEY_ALIAS)' || true
echo "Peringatan: APK yang terpasang dengan key lama perlu di-uninstall sekali. Build berikutnya bisa di-update tanpa uninstall."
