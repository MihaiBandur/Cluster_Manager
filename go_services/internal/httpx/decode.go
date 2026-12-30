//Fiserul se ocupa cu decodarea unei cereri http.

package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const maxBodyBytes = 1 << 20 //cat de mare este body-ul http este 2^20 bytes

const notConformDetail = "Reprezentarea nu este conforma cu structura resursei."

const unknownFieldPrefix = "json: unknown field "

type Validator interface {
	Validate(v *Validation)
}

type Validation struct {
	unsupported []FieldError
	invalid     []FieldError
}

func (v *Validation) Missing(field string) {
	v.Invalid(field, "campul este obligatoriu")
}

// Invalid noteaza o parte a cererii care nu respecta structura resursei, cu un mesaj propriu
func (v *Validation) Invalid(field, message string) {
	v.invalid = append(v.invalid, FieldError{Field: field, Message: message})
}

func (v *Validation) Unsupported(field, message string) {
	v.unsupported = append(v.unsupported, FieldError{Field: field, Message: message})
}

func DecodeJSON(c *gin.Context, dst Validator) bool {
	//se verifica  ca cererea sa fie in forma de json
	if !isJSON(c.GetHeader("Content-Type")) {
		c.Header("Accept", "application/json")
		AbortWithProblem(c, http.StatusUnsupportedMediaType, "Corpul cererii trebuie trimis cu Content-Type: application/json.")
		return false
	}

	data, err := io.ReadAll(http.MaxBytesReader(
		c.Writer, c.Request.Body, maxBodyBytes))
	if err != nil {
		abortDecodeError(c, err)
		return false
	}
	c.Set(bodyKey, logBody(data))
	decoder := json.NewDecoder(bytes.NewBuffer(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		abortDecodeError(c, err)
		return false
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		AbortWithProblem(c, http.StatusBadRequest, "Corpul cererii trebuie sa contina un singur obiect JSON.")
		return false
	}

	return CheckValid(c, dst)
}

func logBody(data []byte) string {
	var line bytes.Buffer
	if err := json.Compact(&line, data); err != nil {
		return fmt.Sprintf("%.1000q", data)
	}
	return fmt.Sprintf("%.1000s", line.String())

}

// Este o functie care verifica conform regulilor de tio DTO daca o cerere este corecta sau nu
func CheckValid(c *gin.Context, dst Validator) bool {
	var v Validation
	dst.Validate(&v)
	switch {
	case len(v.unsupported) > 0:
		AbortWithFields(c, http.StatusUnsupportedMediaType, "Tipul continutului trimis nu este acceptat.", v.unsupported)
		return false
	case len(v.invalid) > 0:
		AbortWithFields(c, http.StatusUnprocessableEntity, "Unele campuri lipsesc sau au valori care nu sunt admise.", v.invalid)
		return false
	}
	return true
}

// mediaType intoarce tipul corpului cererii, fara parametri si cu litere mici
func MediaType(c *gin.Context) string {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil {
		return ""
	}
	return mediaType
}

func isJSON(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == "application/json"
}

func abortDecodeError(c *gin.Context, err error) {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	var tooLargeErr *http.MaxBytesError
	var invalidErr *json.InvalidUnmarshalError

	switch {
	case errors.Is(err, io.EOF):
		AbortWithProblem(c, http.StatusBadRequest, "Corpul cererii lipseste.")
	case errors.Is(err, io.ErrUnexpectedEOF):
		AbortWithProblem(c, http.StatusBadRequest, "JSON invalid: corpul se termina inainte de finalul obiectului.")
	case errors.As(err, &syntaxErr):
		AbortWithProblem(c, http.StatusBadRequest, fmt.Sprintf("JSON invalid: eroare de sintaxa la octetul %d.", syntaxErr.Offset))

	case errors.As(err, &tooLargeErr):
		AbortWithProblem(c, http.StatusRequestEntityTooLarge, fmt.Sprintf("Corpul cererii depaseste limita de %d octeti.", tooLargeErr.Limit))

	case errors.As(err, &typeErr) && typeErr.Field == "":
		AbortWithProblem(c, http.StatusUnprocessableEntity, "Corpul cererii trebuie sa fie un obiect JSON.")
	case errors.As(err, &typeErr):
		AbortWithFields(c, http.StatusUnprocessableEntity, notConformDetail, []FieldError{{
			Field:   typeErr.Field,
			Message: fmt.Sprintf("tip gresit: s-a primit %s, se astepta %s", typeErr.Value, typeErr.Type),
		}})
	case isUnknownField(err):
		AbortWithFields(c, http.StatusUnprocessableEntity, notConformDetail, []FieldError{{
			Field:   unknownFieldName(err),
			Message: "campul nu exista in aceasta resursa",
		}})
	case errors.As(err, &invalidErr):
		panic(err)
	default:
		AbortWithProblem(c, http.StatusBadRequest, "Corpul cererii nu a putut fi citit.")
	}
}

func isUnknownField(err error) bool {
	return strings.HasPrefix(err.Error(), unknownFieldPrefix)
}

func unknownFieldName(err error) string {
	quoted := strings.TrimPrefix(err.Error(), unknownFieldPrefix)
	if name, unquoteErr := strconv.Unquote(quoted); unquoteErr == nil {
		return name
	}
	return quoted
}
