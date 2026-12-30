package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// funcote care citeste daca parametrul de query de tip bool este true sau nu
func QueryBool(c *gin.Context, name string) (*bool, bool) {
	raw, present := c.GetQuery(name)
	if present == false {
		return nil, true
	}
	switch raw {
	case "true":
		value := true
		return &value, true
	case "false":
		value := false
		return &value, true
	}
	AbortWithFields(c, http.StatusBadRequest, "Parametri de tip bool la script nu sut corecti", []FieldError{
		{Field: name,
			Message: "trebuie sa fie true sau false",
		}},
	)
	return nil, false
}

func QueryFlag(c *gin.Context, name string) (bool, bool) {
	raw, present := c.GetQuery(name)
	switch {
	case !present || raw == "false":
		return false, true
	case raw == "" || raw == "true":
		return true, true
	}
	AbortWithFields(c, http.StatusBadRequest, "Parametrii din adresa sunt invalizi.", []FieldError{{
		Field:   name,
		Message: "se scrie fara valoare (?" + name + ") sau cu true/false",
	}})
	return false, false
}
