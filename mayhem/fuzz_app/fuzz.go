// Package fuzz drives the whole registry HTTP app (router, handlers, storage, manifest
// verification) on the in-memory storage driver with no auth.
package fuzz

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/distribution/distribution/v3/configuration"
	"github.com/distribution/distribution/v3/registry/handlers"
	_ "github.com/distribution/distribution/v3/registry/storage/driver/inmemory"
)

var methods = []string{
	http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPost,
	http.MethodPatch, http.MethodDelete,
}

// Fuzz: the input is up to 8 requests separated by 0x00; each is
// "<method byte><path>\n<body>". A fresh app (empty storage) is built per input so a result
// depends only on that input, while earlier requests of one input can set up state (blob
// uploads, then a manifest PUT referencing them).
func Fuzz(data []byte) int {
	if len(data) == 0 {
		return -1
	}
	app := handlers.NewApp(context.Background(), &configuration.Configuration{
		Storage: configuration.Storage{
			"inmemory": configuration.Parameters{},
			"delete":   configuration.Parameters{"enabled": true},
		},
	})
	defer app.Shutdown()

	reqs := bytes.Split(data, []byte{0})
	if len(reqs) > 8 {
		reqs = reqs[:8]
	}
	ok := 0
	for _, raw := range reqs {
		if len(raw) < 2 {
			continue
		}
		method := methods[int(raw[0])%len(methods)]
		head, body, _ := strings.Cut(string(raw[1:]), "\n")
		if !strings.HasPrefix(head, "/") {
			continue
		}
		req, err := http.NewRequest(method, "http://registry.example"+head, io.NopCloser(strings.NewReader(body)))
		if err != nil {
			continue
		}
		if strings.HasPrefix(body, "{") {
			req.Header.Set("Content-Type", "application/vnd.oci.image.manifest.v1+json")
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		ok++
	}
	if ok == 0 {
		return 0
	}
	return 1
}
