package model

import (
	"strings"
	"time"
)

const (
	ServiceUp     = "up"
	ServiceDown   = "down"
	ServiceDisabled = "disabled"
)

// Service 表示一个下游服务节点。
type Service struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	BaseURL    string    `json:"base_url"`
	TimeoutMs  int       `json:"timeout_ms"`
	RetryCount int       `json:"retry_count"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (s *Service) Validate() error {
	s.Name = strings.TrimSpace(s.Name)
	s.BaseURL = strings.TrimSpace(s.BaseURL)
	if s.Name == "" {
		return NewValidationError("name", "服务名称不能为空")
	}
	if s.BaseURL == "" {
		return NewValidationError("base_url", "服务地址不能为空")
	}
	if s.TimeoutMs < 0 {
		return NewValidationError("timeout_ms", "超时时间不能为负")
	}
	if s.RetryCount < 0 {
		return NewValidationError("retry_count", "重试次数不能为负")
	}
	if s.Status == "" {
		s.Status = ServiceUp
	}
	if s.Status != ServiceUp && s.Status != ServiceDown && s.Status != ServiceDisabled {
		return NewValidationError("status", "服务状态不合法")
	}
	return nil
}

type ServiceFilter struct {
	Status  string
	Keyword string
}

func (f ServiceFilter) Match(s *Service) bool {
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(s.Name), k) {
			return false
		}
	}
	return true
}
