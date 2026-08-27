package store

import (
	"sync"

	"apiorchestration/internal/model"
)

type MemoryStore struct {
	mu           sync.RWMutex
	services     map[string]*model.Service
	pipelines    map[string]*model.Pipeline
	steps        map[string]*model.Step
	invocations  map[string]*model.Invocation
	resultCaches map[string]*model.ResultCache
	environments map[string]*model.Environment
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		services:     make(map[string]*model.Service),
		pipelines:    make(map[string]*model.Pipeline),
		steps:        make(map[string]*model.Step),
		invocations:  make(map[string]*model.Invocation),
		resultCaches: make(map[string]*model.ResultCache),
		environments: make(map[string]*model.Environment),
	}
}

var _ Store = (*MemoryStore)(nil)
