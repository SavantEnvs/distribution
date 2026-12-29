// Package fuzz fuzzes image reference / digest grammar parsing.
package fuzz

import (
	"github.com/distribution/reference"
	"github.com/opencontainers/go-digest"
)

func Fuzz(data []byte) int {
	s := string(data)
	hit := 0
	if r, err := reference.Parse(s); err == nil {
		_ = r.String()
		hit = 1
	}
	if n, err := reference.ParseNamed(s); err == nil {
		_ = reference.Path(n)
		_ = reference.Domain(n)
		hit = 1
	}
	if n, err := reference.ParseNormalizedNamed(s); err == nil {
		_ = reference.FamiliarString(n)
		_ = reference.TagNameOnly(n)
		hit = 1
	}
	_, _ = reference.ParseDockerRef(s)
	_, _ = reference.ParseAnyReference(s)
	if d, err := digest.Parse(s); err == nil {
		_ = d.Algorithm()
		_ = d.Encoded()
		hit = 1
	}
	return hit
}
