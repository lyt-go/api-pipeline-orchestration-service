package store

import (
	"apiorchestration/internal/model"
)

func (s *MemoryStore) CreatePipeline(p *model.Pipeline) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.pipelines {
		if exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.pipelines[p.ID] = p
	return nil
}

func (s *MemoryStore) GetPipeline(id string) (*model.Pipeline, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pipelines[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListPipelines() []*model.Pipeline {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Pipeline, 0, len(s.pipelines))
	for _, p := range s.pipelines {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdatePipeline(p *model.Pipeline) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.pipelines[p.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.pipelines {
		if exist.ID != p.ID && exist.Name == p.Name {
			return ErrConflict
		}
	}
	s.pipelines[p.ID] = p
	return nil
}

func (s *MemoryStore) DeletePipeline(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.pipelines[id]; !ok {
		return ErrNotFound
	}
	delete(s.pipelines, id)
	return nil
}
