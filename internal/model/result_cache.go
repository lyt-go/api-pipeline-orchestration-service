package model

import (
	"strings"
	"time"
)

// ResultCache 表示编排结果缓存。
type ResultCache struct {
	ID         string    `json:"id"`
	PipelineID string    `json:"pipeline_id"`
	CacheKey   string    `json:"cache_key"`
	Result     string    `json:"result"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
}

func (c *ResultCache) Validate() error {
	c.PipelineID = strings.TrimSpace(c.PipelineID)
	c.CacheKey = strings.TrimSpace(c.CacheKey)
	c.Result = strings.TrimSpace(c.Result)
	if c.PipelineID == "" {
		return NewValidationError("pipeline_id", "流程 ID 不能为空")
	}
	if c.CacheKey == "" {
		return NewValidationError("cache_key", "缓存键不能为空")
	}
	if c.Result == "" {
		return NewValidationError("result", "缓存结果不能为空")
	}
	return nil
}

type ResultCacheFilter struct {
	PipelineID string
	CacheKey   string
}

func (f ResultCacheFilter) Match(c *ResultCache) bool {
	if f.PipelineID != "" && c.PipelineID != f.PipelineID {
		return false
	}
	if f.CacheKey != "" && c.CacheKey != f.CacheKey {
		return false
	}
	return true
}
