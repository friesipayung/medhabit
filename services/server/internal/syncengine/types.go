// Package syncengine menerapkan protokol sinkronisasi offline-first.
package syncengine

import (
	"encoding/json"
)

// Mutation adalah satu perubahan dari client.
type Mutation struct {
	ID       string          `json:"id"`
	Entity   string          `json:"entity"`
	Op       string          `json:"op"`
	EntityID string          `json:"entity_id"`
	BaseRev  *int            `json:"base_rev"`
	ClientAt string          `json:"client_at"`
	Payload  json.RawMessage `json:"payload"`
}

// PushRequest adalah batch mutasi dari client.
type PushRequest struct {
	DeviceID  *string    `json:"device_id"`
	Mutations []Mutation `json:"mutations"`
}

// SyncError adalah error per mutasi yang dikirim ke client.
type SyncError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Result adalah hasil satu mutasi.
type Result struct {
	ID     string          `json:"id"`
	Status string          `json:"status"`
	Row    json.RawMessage `json:"row"`
	Seq    *int64          `json:"seq"`
	Error  *SyncError      `json:"error,omitempty"`
}

// PushResponse adalah hasil batch push.
type PushResponse struct {
	Results []Result `json:"results"`
}

// Change adalah satu baris change log untuk pull.
type Change struct {
	Seq      int64           `json:"seq"`
	Entity   string          `json:"entity"`
	EntityID string          `json:"entity_id"`
	Op       string          `json:"op"`
	Rev      *int            `json:"rev"`
	Row      json.RawMessage `json:"row"`
}

// PullResponse adalah hasil pull.
type PullResponse struct {
	Changes []Change `json:"changes"`
	NextSeq int64    `json:"next_seq"`
	HasMore bool     `json:"has_more"`
}
