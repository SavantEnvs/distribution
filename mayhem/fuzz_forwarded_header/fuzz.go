// Package fuzz fuzzes the Forwarded / X-Forwarded-* handling of the v2 URL builder.
package fuzz

import (
	"net/http"
	"strings"

	"github.com/distribution/reference"

	v2 "github.com/distribution/distribution/v3/registry/api/v2"
)

var name, _ = reference.WithName("library/ubuntu")

// Fuzz: lines of the input become, in order, Forwarded, X-Forwarded-Proto, X-Forwarded-Host.
func Fuzz(data []byte) int {
	req, _ := http.NewRequest(http.MethodGet, "http://registry.example/v2/", nil)
	parts := strings.SplitN(string(data), "\n", 3)
	for i, h := range []string{"Forwarded", "X-Forwarded-Proto", "X-Forwarded-Host"} {
		if i < len(parts) {
			req.Header.Set(h, parts[i])
		}
	}
	ub := v2.NewURLBuilderFromRequest(req, false)
	_, _ = ub.BuildBaseURL()
	_, _ = ub.BuildTagsURL(name)
	return 1
}
