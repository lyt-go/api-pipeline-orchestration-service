package model

import (
	"strings"
	"time"
)

// Environment 表示一套环境配置（如 dev/staging/prod）。
type Environment struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	BaseURL   string    `json:"base_url"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (e *Environment) Validate() error {
	e.Name = strings.TrimSpace(e.Name)
	e.BaseURL = strings.TrimSpace(e.BaseURL)
	if e.Name == "" {
		return NewValidationError("name", "环境名称不能为空")
	}
	if e.BaseURL == "" {
		return NewValidationError("base_url", "环境基础地址不能为空")
	}
	return nil
}

type EnvironmentFilter struct {
	Keyword string
	Enabled *bool
}

func (f EnvironmentFilter) Match(e *Environment) bool {
	if f.Enabled != nil && e.Enabled != *f.Enabled {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(e.Name), k) {
			return false
		}
	}
	return true
}
