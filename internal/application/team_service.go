package application

import (
	"context"
	"errors"
	"sort"

	"github.com/wyw14/cry-085/internal/domain/access"
	"github.com/wyw14/cry-085/internal/repository/memory"
)

var ErrTeamAccess = errors.New("team operation is not authorized")

type TeamService struct{ Store *memory.Store }

func (s *TeamService) Create(ctx context.Context, actor, organizationID, id, name string) (access.Team, error) {
	if err := s.Store.Context(ctx); err != nil {
		return access.Team{}, err
	}
	org, ok := s.Store.Organizations[organizationID]
	if !ok {
		return access.Team{}, memory.ErrNotFound
	}
	if !org.Can(actor, "team:admin") {
		return access.Team{}, ErrTeamAccess
	}
	team, err := access.NewTeam(id, organizationID, name)
	if err != nil {
		return access.Team{}, err
	}
	s.Store.WithLock(func() {
		if _, exists := s.Store.Teams[id]; !exists {
			s.Store.Teams[id] = team
		} else {
			err = access.ErrTeam
		}
	})
	return team, err
}

func (s *TeamService) AddMember(ctx context.Context, actor, teamID, user string, role access.Role) error {
	if err := s.Store.Context(ctx); err != nil {
		return err
	}
	var err error
	s.Store.WithLock(func() {
		team, ok := s.Store.Teams[teamID]
		if !ok {
			err = memory.ErrNotFound
			return
		}
		org := s.Store.Organizations[team.OrganizationID]
		if !org.Can(actor, "team:admin") {
			err = ErrTeamAccess
			return
		}
		err = team.AddMember(user, role)
		if err == nil {
			s.Store.Teams[teamID] = team
		}
	})
	return err
}

func (s *TeamService) Members(ctx context.Context, actor, teamID string) ([]string, error) {
	if err := s.Store.Context(ctx); err != nil {
		return nil, err
	}
	team, ok := s.Store.Teams[teamID]
	if !ok {
		return nil, memory.ErrNotFound
	}
	if !team.Can(actor, "team:read") && !s.Store.Organizations[team.OrganizationID].Can(actor, "team:admin") {
		return nil, ErrTeamAccess
	}
	users := make([]string, 0, len(team.Members))
	for user := range team.Members {
		users = append(users, user)
	}
	sort.Strings(users)
	return users, nil
}
