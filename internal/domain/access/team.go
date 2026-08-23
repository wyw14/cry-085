package access

import (
	"errors"
	"sort"
	"strings"
)

var ErrTeam = errors.New("team is invalid")

type Team struct {
	ID             string
	OrganizationID string
	Name           string
	Members        map[string]Role
}

func NewTeam(id, organizationID, name string) (Team, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(organizationID) == "" || strings.TrimSpace(name) == "" {
		return Team{}, ErrTeam
	}
	return Team{ID: id, OrganizationID: organizationID, Name: name, Members: make(map[string]Role)}, nil
}

func (t *Team) AddMember(user string, role Role) error {
	if strings.TrimSpace(user) == "" || !validRole(role) {
		return ErrTeam
	}
	if t.Members == nil {
		t.Members = make(map[string]Role)
	}
	t.Members[user] = role
	return nil
}

func (t Team) RemoveMember(user string) error {
	if _, ok := t.Members[user]; !ok {
		return ErrTeam
	}
	delete(t.Members, user)
	return nil
}

func (t Team) Has(user string) bool {
	_, ok := t.Members[user]
	return ok
}

func (t Team) MembersByRole(role Role) []string {
	users := make([]string, 0)
	for user, memberRole := range t.Members {
		if memberRole == role {
			users = append(users, user)
		}
	}
	sort.Strings(users)
	return users
}

func (t Team) Can(user, action string) bool {
	role, ok := t.Members[user]
	if !ok {
		return false
	}
	if role == RoleOwner || role == RoleAdmin {
		return true
	}
	return role == RoleWriter && (action == "branch:create" || action == "merge:submit" || action == "review")
}
