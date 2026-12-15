package generator

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	mathrand "math/rand"
	"time"

	"github.com/Tanishh-13/tachyon/internal/event"
)

var eventTypes = []string{
	"product_viewed",
	"product_added_to_cart",
	"checkout_started",
	"payment_completed",
	"user_signed_up",
}

var sources = []string{
	"web",
	"android",
	"ios",
}

type Generator struct{}

func New() *Generator {
	return &Generator{}
}

func generateUUID() (string, error) {
	b := make([]byte, 16)

	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate event ID: %w", err)
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf(
		"%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	), nil
}

func (g *Generator) Generate() (event.Event, error) {
	eventID, err := generateUUID()
	if err != nil {
		return event.Event{}, err
	}

	eventType := eventTypes[mathrand.Intn(len(eventTypes))]

	e := event.Event{
		EventID:       eventID,
		EventType:     eventType,
		SchemaVersion: 1,
		Timestamp:     time.Now().UTC(),
		UserID:        fmt.Sprintf("user_%d", mathrand.Intn(100000)),
		SessionID:     fmt.Sprintf("session_%d", mathrand.Intn(1000000)),
		Source:        sources[mathrand.Intn(len(sources))],
		Properties:    make(map[string]any),
	}

	switch eventType {
	case "product_viewed":
		e.Properties["product_id"] = fmt.Sprintf("prod_%d", mathrand.Intn(10000))
		e.Properties["category"] = "electronics"
		e.Properties["price"] = mathrand.Intn(100000)

	case "product_added_to_cart":
		e.Properties["product_id"] = fmt.Sprintf("prod_%d", mathrand.Intn(10000))
		e.Properties["quantity"] = mathrand.Intn(5) + 1

	case "checkout_started":
		e.Properties["cart_value"] = mathrand.Intn(100000)

	case "payment_completed":
		e.Properties["order_id"] = fmt.Sprintf("order_%d", mathrand.Intn(100000))
		e.Properties["amount"] = mathrand.Intn(100000)
		e.Properties["payment_method"] = "UPI"

	case "user_signed_up":
		e.Properties["signup_method"] = "google"
		e.Properties["referral_source"] = "organic"
	}

	if err := e.Validate(); err != nil {
		return event.Event{}, fmt.Errorf("generated invalid event: %w", err)
	}

	return e, nil
}