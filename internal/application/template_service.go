package application

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/wyw14/cry-085/internal/domain/access"
	"github.com/wyw14/cry-085/internal/domain/workflow"
	"github.com/wyw14/cry-085/internal/platform"
	"github.com/wyw14/cry-085/internal/repository/memory"
)

var ErrTemplateAccess = errors.New("template operation is not authorized")

type TemplateService struct {
	Store *memory.Store
	Clock platform.Clock
	IDs   platform.IDGenerator
}

func (s *TemplateService) Publish(ctx context.Context, actor string, template workflow.Template) (workflow.Template, error) {
	if err := s.Store.Context(ctx); err != nil {
		return workflow.Template{}, err
	}
	if template.ID == "" {
		template.ID = s.IDs.NewID()
	}
	if template.PublishedAt.IsZero() {
		template.PublishedAt = s.Clock.Now()
	}
	if err := template.Validate(); err != nil {
		return workflow.Template{}, err
	}
	allowed := false
	s.Store.WithRead(func() {
		for _, organization := range s.Store.Organizations {
			if organization.Can(actor, "template:publish") {
				allowed = true
				break
			}
		}
	})
	if !allowed {
		return workflow.Template{}, ErrTemplateAccess
	}
	var conflict bool
	s.Store.WithLock(func() {
		for _, current := range s.Store.Templates {
			if current.Name == template.Name && current.Version >= template.Version {
				conflict = true
				return
			}
		}
		if !conflict {
			s.Store.Templates[template.ID] = template
		}
	})
	if conflict {
		return workflow.Template{}, workflow.ErrInvalidTemplate
	}
	return template, nil
}

func (s *TemplateService) Get(ctx context.Context, id string) (workflow.Template, error) {
	if err := s.Store.Context(ctx); err != nil {
		return workflow.Template{}, err
	}
	s.Store.WithRead(func() {})
	template, ok := s.Store.Templates[id]
	if !ok {
		return workflow.Template{}, memory.ErrNotFound
	}
	return template, nil
}

func (s *TemplateService) Versions(ctx context.Context, name string) ([]workflow.Template, error) {
	if err := s.Store.Context(ctx); err != nil {
		return nil, err
	}
	items := make([]workflow.Template, 0)
	s.Store.WithRead(func() {
		for _, template := range s.Store.Templates {
			if template.Name == name {
				items = append(items, template)
			}
		}
	})
	sort.Slice(items, func(i, j int) bool { return items[i].Version < items[j].Version })
	return items, nil
}

func (s *TemplateService) CloneForEdit(ctx context.Context, id, actor string) (workflow.Template, error) {
	template, err := s.Get(ctx, id)
	if err != nil {
		return workflow.Template{}, err
	}
	if !s.canEdit(actor) {
		return workflow.Template{}, ErrTemplateAccess
	}
	template.ID = s.IDs.NewID()
	template.Version++
	template.PublishedAt = time.Time{}
	return template, nil
}

func (s *TemplateService) canEdit(actor string) bool {
	allowed := false
	s.Store.WithRead(func() {
		for _, organization := range s.Store.Organizations {
			if access.RoleAdmin == organization.MemberRoles[actor] || access.RoleOwner == organization.MemberRoles[actor] {
				allowed = true
			}
		}
	})
	return allowed
}
