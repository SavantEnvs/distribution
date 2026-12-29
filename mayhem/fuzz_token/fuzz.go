// Package fuzz fuzzes JWT parsing and verification of registry bearer tokens.
package fuzz

import (
	fuzz "github.com/AdaLogics/go-fuzz-headers"
	"github.com/go-jose/go-jose/v4"

	"github.com/distribution/distribution/v3/registry/auth/token"
)

func Fuzz(data []byte) int {
	ff := fuzz.NewConsumer(data)
	raw, err := ff.GetString()
	if err != nil {
		return -1
	}
	opts := token.VerifyOptions{}
	if err := ff.GenerateStruct(&opts); err != nil {
		return -1
	}
	tk, err := token.NewToken(raw, []jose.SignatureAlgorithm{jose.EdDSA, jose.RS384, jose.ES256})
	if err != nil {
		return 0
	}
	if _, err := tk.Verify(opts); err != nil {
		return 0
	}
	_, _ = tk.VerifySigningKey(opts)
	return 1
}
