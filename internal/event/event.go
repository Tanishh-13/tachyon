package event

import "time"

type Event struct {
	EventID       string         `json:"event_id"`
	EventType     string         `json:"event_type"`
	SchemaVersion int            `json:"schema_version"`
	Timestamp     time.Time      `json:"timestamp"`
	UserID        string         `json:"user_id"`
	SessionID     string         `json:"session_id"`
	Source        string         `json:"source"`
	Properties    map[string]any `json:"properties"`
}