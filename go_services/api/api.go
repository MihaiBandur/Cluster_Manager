package api

import (
	_ "embed"

	"fmt"

	"github.com/goccy/go-yaml"
)

var source []byte

func JSON() ([]byte, error) {
	document, error := yaml.YAMLToJSON(source)
	if error != nil {
		return nil, fmt.Errorf("api/openapi.yaml: %w", error)
	}
	return document, nil

}
