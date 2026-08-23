package workflow

import (
	"errors"
	"sort"
	"sync"
)

var (
	ErrTemplateVersion = errors.New("template version must advance")
	ErrTemplateMissing = errors.New("workflow template is missing")
)

type TemplateRegistry struct {
	mu       sync.RWMutex
	versions map[string][]Template
}

func NewTemplateRegistry() *TemplateRegistry {
	return &TemplateRegistry{versions: make(map[string][]Template)}
}

func (r *TemplateRegistry) Publish(template Template) error {
	if err := template.Validate(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	items := r.versions[template.Name]
	if len(items) > 0 && template.Version <= items[len(items)-1].Version {
		return ErrTemplateVersion
	}
	template.PublishedAt = template.PublishedAt.UTC()
	r.versions[template.Name] = append(items, cloneTemplate(template))
	return nil
}

func (r *TemplateRegistry) Get(name string, version int) (Template, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, item := range r.versions[name] {
		if item.Version == version {
			return cloneTemplate(item), nil
		}
	}
	return Template{}, ErrTemplateMissing
}

func (r *TemplateRegistry) Latest(name string) (Template, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := r.versions[name]
	if len(items) == 0 {
		return Template{}, ErrTemplateMissing
	}
	return cloneTemplate(items[len(items)-1]), nil
}

func (r *TemplateRegistry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.versions))
	for name := range r.versions {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (r *TemplateRegistry) History(name string) []Template {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := r.versions[name]
	out := make([]Template, len(items))
	for i, item := range items {
		out[i] = cloneTemplate(item)
	}
	return out
}

func cloneTemplate(template Template) Template {
	template.Protected = copyBoolMap(template.Protected)
	template.BranchTypes = copyBranchRules(template.BranchTypes)
	template.CommitRules.Prefix = append([]string(nil), template.CommitRules.Prefix...)
	template.RequiredChecks = append([]string(nil), template.RequiredChecks...)
	return template
}

func copyBoolMap(input map[string]bool) map[string]bool {
	if input == nil {
		return nil
	}
	out := make(map[string]bool, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}

func copyBranchRules(input map[string]BranchRule) map[string]BranchRule {
	if input == nil {
		return nil
	}
	out := make(map[string]BranchRule, len(input))
	for key, value := range input {
		value.Source = append([]string(nil), value.Source...)
		out[key] = value
	}
	return out
}
