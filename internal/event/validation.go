package event

import (
	"fmt"
	"strings"
)

func (e Event) Validate() error {
	if strings.TrimSpace(e.EventID) == "" {
		return fmt.Errorf("event_id cannot be empty")
	}
	if strings.TrimSpace(e.EventType) == "" {
		return fmt.Errorf("event_type cannot be empty")
	}
	if e.SchemaVersion <= 0 {
		return fmt.Errorf("invalid schema_version")
	}
	if e.Timestamp.IsZero() {
		return fmt.Errorf("timestamp cannot be zero")
	}
	if strings.TrimSpace(e.UserID) == "" {
		return fmt.Errorf("user_id cannot be empty")
	}
	if strings.TrimSpace(e.SessionID) == "" {
		return fmt.Errorf("session_id cannot be empty")
	}
	if strings.TrimSpace(e.Source) == "" {
		return fmt.Errorf("source cannot be empty")
	}
	return nil
}