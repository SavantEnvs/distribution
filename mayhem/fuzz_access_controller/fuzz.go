// Package fuzz fuzzes the token-auth access controller (Authorization: Bearer ...).
package fuzz

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/go-jose/go-jose/v4"

	"github.com/distribution/distribution/v3/registry/auth"
	"github.com/distribution/distribution/v3/registry/auth/token"
)

var (
	ac     auth.AccessController
	signer jose.Signer
)

func init() {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "fuzz"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "ac")
	if err != nil {
		panic(err)
	}
	bundle := filepath.Join(dir, "bundle.pem")
	if err := os.WriteFile(bundle, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		panic(err)
	}
	ac, err = auth.GetAccessController("token", map[string]any{
		"realm": "https://auth.example/token", "issuer": "issuer", "service": "service",
		"rootcertbundle": bundle,
	})
	if err != nil {
		panic(err)
	}
	kid := token.GetJWKThumbprint(&key.PublicKey)
	signer, err = jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: jose.JSONWebKey{Key: key, KeyID: kid}}, nil)
	if err != nil {
		panic(err)
	}
}

// Fuzz: first byte even => the rest is the raw bearer string; odd => the rest is the
// claim set of a token signed with the trusted key (reaches claim/access checks).
func Fuzz(data []byte) int {
	if len(data) < 2 {
		return -1
	}
	bearer := string(data[1:])
	if data[0]%2 == 1 {
		obj, err := signer.Sign(data[1:])
		if err != nil {
			return -1
		}
		bearer, err = obj.CompactSerialize()
		if err != nil {
			return -1
		}
	}
	req, _ := http.NewRequest(http.MethodGet, "http://registry.example/v2/", nil)
	req.Header.Set("Authorization", "Bearer "+bearer)
	_, err := ac.Authorized(req, auth.Access{
		Resource: auth.Resource{Type: "repository", Name: "foo/bar"}, Action: "pull",
	})
	if err != nil {
		return 0
	}
	return 1
}
