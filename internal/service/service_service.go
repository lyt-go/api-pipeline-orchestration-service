package service

import (
	"sort"
	"time"

	"apiorchestration/internal/model"
	"apiorchestration/pkg/idgen"
)

func (s *Service) CreateService(in model.Service) (*model.Service, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateService(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetService(id string) (*model.Service, error) {
	return s.store.GetService(id)
}

func (s *Service) ListServices(filter model.ServiceFilter, page, size int) ([]*model.Service, int, error) {
	all := s.store.ListServices()
	matched := make([]*model.Service, 0, len(all))
	for _, svc := range all {
		if filter.Match(svc) {
			matched = append(matched, svc)
		}
	}
	sort.Slice(matched, func(a, b int) bool { return matched[a].Name < matched[b].Name })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Service{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateService(id string, in model.Service) (*model.Service, error) {
	exist, err := s.store.GetService(id)
	if err != nil {
		return nil, err
	}
	exist.Name = in.Name
	exist.BaseURL = in.BaseURL
	exist.TimeoutMs = in.TimeoutMs
	exist.RetryCount = in.RetryCount
	exist.Status = in.Status
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateService(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteService(id string) error {
	if _, err := s.store.GetService(id); err != nil {
		return err
	}
	return s.store.DeleteService(id)
}
