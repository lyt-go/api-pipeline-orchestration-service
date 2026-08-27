package service

import (
	"sort"
	"time"

	"apiorchestration/internal/model"
	"apiorchestration/pkg/idgen"
)

func (s *Service) CreateStep(in model.Step) (*model.Step, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPipeline(in.PipelineID); err != nil {
		return nil, model.NewValidationError("pipeline_id", "流程不存在")
	}
	if _, err := s.store.GetService(in.ServiceID); err != nil {
		return nil, model.NewValidationError("service_id", "下游服务不存在")
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreateStep(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetStep(id string) (*model.Step, error) {
	return s.store.GetStep(id)
}

func (s *Service) ListSteps(filter model.StepFilter, page, size int) ([]*model.Step, int, error) {
	all := s.store.ListSteps()
	matched := make([]*model.Step, 0, len(all))
	for _, st := range all {
		if filter.Match(st) {
			matched = append(matched, st)
		}
	}
	sort.Slice(matched, func(a, b int) bool { return matched[a].Order < matched[b].Order })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Step{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateStep(id string, in model.Step) (*model.Step, error) {
	exist, err := s.store.GetStep(id)
	if err != nil {
		return nil, err
	}
	exist.ServiceID = in.ServiceID
	exist.Method = in.Method
	exist.Path = in.Path
	exist.Order = in.Order
	exist.Condition = in.Condition
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateStep(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteStep(id string) error {
	if _, err := s.store.GetStep(id); err != nil {
		return err
	}
	return s.store.DeleteStep(id)
}
