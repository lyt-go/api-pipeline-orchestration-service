package store

import (
	"apiorchestration/internal/model"
)

func (s *MemoryStore) CreateResultCache(c *model.ResultCache) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resultCaches[c.ID] = c
	return nil
}

func (s *MemoryStore) GetResultCache(id string) (*model.ResultCache, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.resultCaches[id]
	if !ok {
		return nil, ErrNotFound
	}
	return c, nil
}

func (s *MemoryStore) ListResultCaches() []*model.ResultCache {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ResultCache, 0, len(s.resultCaches))
	for _, c := range s.resultCaches {
		list = append(list, c)
	}
	return list
}

func (s *MemoryStore) DeleteResultCache(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.resultCaches[id]; !ok {
		return ErrNotFound
	}
	delete(s.resultCaches, id)
	return nil
}
