package auth

type Role int

const (
	RoleUnknown Role = iota
	RoleAdmin
	RoleMaintainer
)

type Identity struct {
	UID  string
	Role Role
}

func (i Identity) IsAdmin() bool {
	return i.Role == RoleAdmin
}
func (i Identity) IsMaintainer() bool {
	return i.Role == RoleMaintainer
}

func (r Role) String() string {
	switch r {
	case RoleAdmin:
		return "admin"
	case RoleMaintainer:
		return "maintainer"
	}
	return "rol necunoscut"
}
