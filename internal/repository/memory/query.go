package memory

import (
	"github.com/wyw14/cry-085/internal/domain/repository"
	"sort"
)

func (s *Store) ListRepositories(orgID string, offset, limit int, order string) []repository.Repository {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]repository.Repository, 0)
	for _, repo := range s.Repositories {
		if repo.OrganizationID == orgID {
			values = append(values, repo)
		}
	}
	sort.Slice(values, func(i, j int) bool {
		if order == "name_desc" {
			return values[i].Name > values[j].Name
		}
		return values[i].Name < values[j].Name
	})
	if offset < 0 {
		offset = 0
	}
	if offset > len(values) {
		offset = len(values)
	}
	end := offset + limit
	if limit <= 0 || end > len(values) {
		end = len(values)
	}
	return append([]repository.Repository(nil), values[offset:end]...)
}
