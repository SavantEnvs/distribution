// Package fuzz fuzzes the registry YAML configuration parser.
package fuzz

import (
	"bytes"

	"github.com/distribution/distribution/v3/configuration"
)

func Fuzz(data []byte) int {
	cfg, err := configuration.Parse(bytes.NewReader(data))
	if err != nil {
		return 0
	}
	_ = cfg.Storage.Type()
	_ = cfg.Auth.Type()
	return 1
}
