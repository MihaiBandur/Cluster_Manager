package dto

import (
	"go.mongodb.org/mongo-driver/v2/bson"

	"job-management-service/internal/httpx"
)

// transformam acele id-uri mongodb(bytes) in string-uri
func hexIDs(ids []bson.ObjectID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.Hex())
	}
	return out
}

type Ref struct {
	ID    string      `json:"id"`
	Links httpx.Links `json:"_links"`
}
