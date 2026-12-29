// Package fuzz fuzzes the WWW-Authenticate challenge parser used by the client and proxy.
package fuzz

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/distribution/distribution/v3/internal/client/auth/challenge"
)

func Fuzz(data []byte) int {
	resp := &http.Response{
		StatusCode: http.StatusUnauthorized,
		Header:     http.Header{"Www-Authenticate": strings.Split(string(data), "\n")},
		Request:    &http.Request{URL: &url.URL{Scheme: "https", Host: "registry.example", Path: "/v2/"}},
	}
	cs := challenge.ResponseChallenges(resp)
	if len(cs) == 0 {
		return 0
	}
	m := challenge.NewSimpleManager()
	_ = m.AddResponse(resp)
	_, _ = m.GetChallenges(*resp.Request.URL)
	return 1
}
