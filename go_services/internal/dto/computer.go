package dto

import (
	"strings"

	"job-management-service/internal/httpx"
	"job-management-service/internal/model"
)

type ComputerRequest struct {
	IP       *string `json:"IP"`
	Hostname *string `json:"hostname" validate:"optional"`
}

func (r *ComputerRequest) Validate(v *httpx.Validation) {
	if r.IP == nil {
		v.Missing("IP")
	} else if _, ok := canonicalIP(*r.IP); ok == false {
		v.Invalid("IP", "Nu este o adresa IP valida")
	}
	if r.Hostname != nil && isHostname(*r.Hostname) == false {
		v.Invalid("hostname", "Nu avem un hostname valid.")
	}
}

func (r *ComputerRequest) ToModel() model.Computer {
	ip, _ := canonicalIP(*r.IP)
	computer := model.Computer{IP: ip}
	if r.Hostname != nil {
		computer.Hostname = strings.ToLower(*r.Hostname)
	}
	return computer
}

// reprezentarea computer trimisa catre client
type Computer struct {
	ID       string      `json:"id"`
	IP       string      `json:"IP"`
	Hostname string      `json:"hostname,omitempty" validate:"optional"`
	IDScript []string    `json:"id_script"`
	IDUsers  []string    `json:"id_users"`
	Links    httpx.Links `json:"_links"`
}

// NewComputer construieste reprezentarea; link-urile le alege controller-ul, dupa rol.
func NewComputer(computer model.Computer, links httpx.Links) Computer {
	return Computer{
		ID:       computer.ID.Hex(),
		IP:       computer.IP,
		Hostname: computer.Hostname,
		IDScript: hexIDs(computer.IDScript),
		IDUsers:  hexIDs(computer.IDUsers),
		Links:    links,
	}
}
