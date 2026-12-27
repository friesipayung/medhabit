//go:build android

package app

import (
	"encoding/json"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func shareNative(text, url, imageBase64 string) (bool, error) {
	payload, err := json.Marshal(map[string]string{
		"text":        text,
		"url":         url,
		"imageBase64": imageBase64,
		"imageName":   "medhabit-undangan.png",
	})
	if err != nil {
		return false, err
	}
	application.Android.Share(string(payload))
	return true, nil
}
