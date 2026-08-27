package service

import (
	"sort"
	"time"

	"apiorchestration/internal/model"
	"apiorchestration/pkg/idgen"
)

func (s *Service) CreatePipeline(in model.Pipeline) (*model.Pipeline, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	in.ID = idgen.Hex()
	in.Status = model.PipelineDraft
	in.CreatedAt = now
	in.UpdatedAt = now
	if err := s.store.CreatePipeline(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetPipeline(id string) (*model.Pipeline, error) {
	return s.store.GetPipeline(id)
}

func (s *Service) ListPipelines(filter model.PipelineFilter, page, size int) ([]*model.Pipeline, int, error) {
	all := s.store.ListPipelines()
	matched := make([]*model.Pipeline, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(a, b int) bool { return matched[a].Name < matched[b].Name })
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Pipeline{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdatePipeline(id string, in model.Pipeline) (*model.Pipeline, error) {
	exist, err := s.store.GetPipeline(id)
	if err != nil {
		return nil, err
	}
	exist.Name = in.Name
	exist.Description = in.Description
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdatePipeline(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// TransitionPipeline 推进流程状态机（draft -> active/disabled，disabled -> active）。
func (s *Service) TransitionPipeline(id, to string) (*model.Pipeline, error) {
	p, err := s.store.GetPipeline(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransition(p.Status, to) {
		return nil, model.NewValidationError("status", "非法的状态流转: "+p.Status+" -> "+to)
	}
	p.Status = to
	p.UpdatedAt = time.Now()
	if err := s.store.UpdatePipeline(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Service) DeletePipeline(id string) error {
	if _, err := s.store.GetPipeline(id); err != nil {
		return err
	}
	return s.store.DeletePipeline(id)
}
