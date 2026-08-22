package access

import (
	"errors"
	"strings"
)

var ErrUnauthorized = errors.New("actor is not authorized")

type Organization struct {
	ID          string
	Name        string
	OwnerID     string
	MemberRoles map[string]Role
}

type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleWriter Role = "writer"
	RoleReader Role = "reader"
)

func NewOrganization(id, name, owner string) (Organization, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(name) == "" || strings.TrimSpace(owner) == "" {
		return Organization{}, ErrUnauthorized
	}
	return Organization{ID: id, Name: name, OwnerID: owner, MemberRoles: map[string]Role{owner: RoleOwner}}, nil
}

func (o *Organization) AddMember(user string, role Role) error {
	if user == "" || !validRole(role) {
		return ErrUnauthorized
	}
	if o.MemberRoles == nil {
		o.MemberRoles = make(map[string]Role)
	}
	o.MemberRoles[user] = role
	return nil
}

func (o Organization) Can(user string, action string) bool {
	role, ok := o.MemberRoles[user]
	if !ok {
		return false
	}
	if role == RoleOwner || role == RoleAdmin {
		return true
	}
	return role == RoleWriter && (action == "branch:create" || action == "merge:submit" || action == "review")
}

func validRole(role Role) bool {
	return role == RoleOwner || role == RoleAdmin || role == RoleWriter || role == RoleReader
}
