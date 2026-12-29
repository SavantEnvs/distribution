// Package fuzz fuzzes registry API error JSON decoding.
package fuzz

import (
	"encoding/json"

	"github.com/distribution/distribution/v3/registry/api/errcode"
)

func Fuzz(data []byte) int {
	hit := 0
	var errs errcode.Errors
	if err := json.Unmarshal(data, &errs); err == nil {
		_ = errs.Error()
		_, _ = json.Marshal(errs)
		hit = 1
	}
	var e errcode.Error
	if err := json.Unmarshal(data, &e); err == nil {
		_ = e.Error()
		_, _ = json.Marshal(e)
		hit = 1
	}
	_ = errcode.ParseErrorCode(string(data))
	return hit
}
