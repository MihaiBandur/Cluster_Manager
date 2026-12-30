package dto

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
)

// marimea maxima a unui fisier
const MaxScriptBytes = 1 << 20

// Campurile acceptate in formularul de upload
var uploadFields = []string{"name", "store_comp", "is_active", "file"}

// numele fiserului pe care vrem sa il punem
var scriptFileName = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]{0,99}$`)

// este formularul multipart/form-data pentru POST /scripts (upload, L3 2.2).
type ScriptUpload struct {
	Name      *string
	StoreComp *string
	IsActive  *string
	FileName  string
	Content   []byte
	HasFile   bool
	Unknown   []string // campuri care nu ar trebuie sa existe in aceast
}

func (u *ScriptUpload) Validate(v *httpx.Validation) {
	for _, field := range u.Unknown {
		v.Invalid(field, "Nu este un camp cunoscut pentru incarcarea unui fisier")
	}
	requireText(v, "name", u.Name)
	requireAbsolutePath(v, "store_comp", u.StoreComp)
	if u.IsActive != nil && *u.IsActive != "true" && *u.IsActive != "false" {
		v.Invalid("is_active", "trebuie sa fie true sau false")
	}

	switch {
	case !u.HasFile:
		v.Missing("file")
	case !isText(u.Content):
		v.Unsupported("file", "trebuie sa fie un fisier text (UTF-8)")
	case len(u.Content) == 0:
		v.Invalid("file", "fisierul este gol")
	case !scriptFileName.MatchString(u.FileName):
		v.Invalid("file", "numele fisierului poate contine doar litere, cifre, '.', '_' si '-'")
	}
}

// verificam daca fisierul este in format utf-8
func isText(content []byte) bool {
	return utf8.Valid(content) && !bytes.Contains(content, []byte{0})
}

// IsUploadField spune daca un camp din formular face parte din resursa.
func IsUploadField(name string) bool {
	return slices.Contains(uploadFields, name)
}

// ToModel construieste scriptul; storePath e calea la care serverul a salvat fisierul.
func (u *ScriptUpload) ToModel(storePath string) model.Script {
	return model.Script{
		Name:      strings.TrimSpace(*u.Name),
		StorePath: storePath,
		StoreComp: *u.StoreComp,
		IsActive:  u.IsActive != nil && *u.IsActive == "true",
	}
}
