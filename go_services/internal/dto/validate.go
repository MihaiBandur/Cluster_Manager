package dto

import (
	"net/netip"
	"path"
	"regexp"
	"strings"

	"job-management-service/internal/httpx"
)

// verifica daca un field are o valoare in el
func requireText(v *httpx.Validation, field string, value *string) {
	switch {
	case value == nil:
		v.Missing(field)
	case strings.TrimSpace(*value) == "":
		v.Invalid(field, "nu poate fi gol")

	}
}

// verificam daca calea primita este o cale abosulta simplifcata
func requireAbsolutePath(v *httpx.Validation, field string, value *string) {
	switch {
	case value == nil:
		v.Missing(field)
	case path.IsAbs(*value) == false || path.Clean(*value) != *value:
		v.Invalid(field, "trebuie sa fie o cale abosuluta simplificata ")
	}

}

// verifica daca este o adresa ip valida si o intoarce intr-o singira forma
func canonicalIP(value string) (string, bool) {
	addr, err := netip.ParseAddr(value)
	if err != nil || addr.Zone() != "" {
		return "", false
	}

	return addr.Unmap().String(), true
}

var hostnameLabel = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

// verificam daca un hostname este valid
func isHostname(hostname string) bool {
	if len(hostname) == 0 || len(hostname) > 253 {
		return false
	}

	for _, piece := range strings.Split(hostname, ".") {
		if !hostnameLabel.MatchString(piece) {
			return false
		}
	}

	return true
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func CanonicalUID(value string) (string, bool) {
	return strings.ToLower(value), uuidPattern.MatchString(value)
}
