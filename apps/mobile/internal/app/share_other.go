//go:build !android

package app

func shareNative(text, url, imageBase64 string) (bool, error) {
	return false, nil
}
