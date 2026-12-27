package app

import (
	"errors"
	"strings"
)

// ShareInvite membuka lembar berbagi sistem. Di Android gambar QR ikut
// dilampirkan, di platform lain fungsi ini mengembalikan false agar frontend
// memakai Web Share API atau menyalin pesan.
func (a *App) ShareInvite(text, url, imageBase64 string) (bool, error) {
	if strings.TrimSpace(text) == "" && strings.TrimSpace(url) == "" {
		return false, errors.New("pesan undangan kosong")
	}
	if strings.HasPrefix(imageBase64, "data:") {
		if comma := strings.Index(imageBase64, ","); comma >= 0 {
			imageBase64 = imageBase64[comma+1:]
		}
	}
	return shareNative(text, url, imageBase64)
}
