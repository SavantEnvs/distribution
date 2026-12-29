// Package fuzz fuzzes manifest deserialization (schema2, OCI manifest/index, manifest list).
package fuzz

import (
	"github.com/distribution/distribution/v3"
	_ "github.com/distribution/distribution/v3/manifest/manifestlist"
	_ "github.com/distribution/distribution/v3/manifest/ocischema"
	_ "github.com/distribution/distribution/v3/manifest/schema2"
)

var mediaTypes = []string{
	"application/vnd.docker.distribution.manifest.v2+json",
	"application/vnd.oci.image.manifest.v1+json",
	"application/vnd.oci.image.index.v1+json",
	"application/vnd.docker.distribution.manifest.list.v2+json",
	"application/json",
}

// Fuzz: first byte selects the Content-Type, the rest is the manifest body.
func Fuzz(data []byte) int {
	if len(data) < 2 {
		return -1
	}
	mt := mediaTypes[int(data[0])%len(mediaTypes)]
	m, desc, err := distribution.UnmarshalManifest(mt, data[1:])
	if err != nil {
		return 0
	}
	_ = desc
	_, _, _ = m.Payload()
	_ = m.References()
	return 1
}
