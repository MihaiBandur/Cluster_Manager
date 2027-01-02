package dto

import (
	"strings"

	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
)

type UserRequest struct {
	IDUserGRPC *string `json:"id_user_grpc"`
}

func (r *UserRequest) Validate(v *httpx.Validation) {
	if r.IDUserGRPC == nil {
		v.Missing("id_user_grpc")
	} else if uuidPattern.MatchString(*r.IDUserGRPC) == false {
		v.Invalid("id_user_grpc", "UUID-ul nu este valid.")
	}
}

func (r *UserRequest) UID() string {
	return strings.ToLower(*r.IDUserGRPC)
}

func (r *UserRequest) ToModel(userName string) model.User {
	return model.User{IDUserGRPC: r.UID(), UserName: userName}
}

type AssignmentRequest struct {
	Username *string `json:"username"`
}

func (r *AssignmentRequest) Validate(v *httpx.Validation) {
	requireText(v, "username", r.Username)
}

// este reprezentarea in format json a unui utilizator pentru o cerere http trimisa clientului
type User struct {
	ID          string       `json:"id"`
	IDUserGRPC  string       `json:"id_user_grpc"`
	UserName    string       `json:"userName"`
	IDCompClust []ManagedRef `json:"id_comp_clust"`
	Links       httpx.Links  `json:"_links"`
}

// ManagedRef este un element din id_comp_clust {id, tip}.
type ManagedRef struct {
	ID  string `json:"id"`
	Tip string `json:"tip"`
}

// NewUser construieste reprezentarea
func NewUser(user model.User, links httpx.Links) User {
	refs := make([]ManagedRef, 0, len(user.IDCompClust))
	for _, ref := range user.IDCompClust {
		refs = append(refs, ManagedRef{ID: ref.ID.Hex(), Tip: ref.Tip})
	}
	return User{
		ID:          user.ID.Hex(),
		IDUserGRPC:  user.IDUserGRPC,
		UserName:    user.UserName,
		IDCompClust: refs,
		Links:       links,
	}
}
