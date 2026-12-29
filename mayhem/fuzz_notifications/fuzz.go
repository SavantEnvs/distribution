// Package fuzz fuzzes the webhook event JSON of the notifications package.
package fuzz

import (
	"encoding/json"

	"github.com/distribution/distribution/v3/notifications"
)

func Fuzz(data []byte) int {
	hit := 0
	var ev notifications.Event
	if err := json.Unmarshal(data, &ev); err == nil {
		_ = ev.String()
		if out, err := json.Marshal(ev); err == nil {
			var back notifications.Event
			_ = json.Unmarshal(out, &back)
		}
		hit = 1
	}
	// Envelope.Events is a slice of an interface type and cannot be decoded
	// into directly; decode the same wire format into concrete events.
	var env struct {
		Events []notifications.Event `json:"events,omitempty"`
	}
	if err := json.Unmarshal(data, &env); err == nil {
		for _, e := range env.Events {
			_ = e.String()
		}
		_, _ = json.Marshal(env)
		hit = 1
	}
	// The real Envelope type: unmarshal and re-marshal.
	var real notifications.Envelope
	if err := json.Unmarshal(data, &real); err == nil {
		_, _ = json.Marshal(real)
		hit = 1
	}
	return hit
}
