package service

import (
	"sort"
	"time"

	"apiorchestration/internal/model"
	"apiorchestration/pkg/idgen"
)

func (s *Service) CreateEnvironment(in model.Environment) (*model.Environment, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateEnvironment(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetEnvironment(id string) (*model.Environment, error) {
	return s.store.GetEnvironment(id)
}

func (s *Service) ListEnvironments(filter model.EnvironmentFilter, page, size int) ([]*model.Environment, int, error) {
	all := s.store.ListEnvironments()
	matched := make([]*model.Environment, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(a, b int) bool { return matched[a].Name < matched[b].Name })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Environment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateEnvironment(id string, in model.Environment) (*model.Environment, error) {
	exist, err := s.store.GetEnvironment(id)
	if err != nil {
		return nil, err
	}
	exist.Name = in.Name
	exist.BaseURL = in.BaseURL
	exist.Enabled = in.Enabled
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateEnvironment(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteEnvironment(id string) error {
	if _, err := s.store.GetEnvironment(id); err != nil {
		return err
	}
	return s.store.DeleteEnvironment(id)
}
