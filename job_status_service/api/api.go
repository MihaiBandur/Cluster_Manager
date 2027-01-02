package api

import (
	_ "embed" // necesar pentru //go:embed
	"fmt"

	"github.com/goccy/go-yaml"
)

//go:embed openapi.yaml
var source []byte

func JSON() ([]byte, error) {
	document, err := yaml.YAMLToJSON(source)
	if err != nil {
		return nil, fmt.Errorf("api/openapi.yaml: %w", err)
	}
	return document, nil
}
