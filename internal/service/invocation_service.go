package service

import (
	"sort"

	"apiorchestration/internal/model"
)

func (s *Service) GetInvocation(id string) (*model.Invocation, error) {
	return s.store.GetInvocation(id)
}

func (s *Service) ListInvocations(filter model.InvocationFilter, page, size int) ([]*model.Invocation, int, error) {
	all := s.store.ListInvocations()
	matched := make([]*model.Invocation, 0, len(all))
	for _, i := range all {
		if filter.Match(i) {
			matched = append(matched, i)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].StartedAt.After(matched[b].StartedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Invocation{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteInvocation(id string) error {
	if _, err := s.store.GetInvocation(id); err != nil {
		return err
	}
	return s.store.DeleteInvocation(id)
}
