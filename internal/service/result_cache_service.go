package service

import (
	"sort"
	"time"

	"apiorchestration/internal/model"
	"apiorchestration/pkg/idgen"
)

func (s *Service) CreateResultCache(in model.ResultCache) (*model.ResultCache, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPipeline(in.PipelineID); err != nil {
		return nil, model.NewValidationError("pipeline_id", "流程不存在")
	}
	in.ID = idgen.Hex()
	in.CreatedAt = time.Now()
	if err := s.store.CreateResultCache(&in); err != nil {
		return nil, err
	}
	return &in, nil
}

func (s *Service) GetResultCache(id string) (*model.ResultCache, error) {
	return s.store.GetResultCache(id)
}

func (s *Service) ListResultCaches(filter model.ResultCacheFilter, page, size int) ([]*model.ResultCache, int, error) {
	all := s.store.ListResultCaches()
	matched := make([]*model.ResultCache, 0, len(all))
	for _, c := range all {
		if filter.Match(c) {
			matched = append(matched, c)
		}
	}
	sort.Slice(matched, func(a, b int) bool {
		return matched[a].CreatedAt.After(matched[b].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.ResultCache{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteResultCache(id string) error {
	if _, err := s.store.GetResultCache(id); err != nil {
		return err
	}
	return s.store.DeleteResultCache(id)
}
