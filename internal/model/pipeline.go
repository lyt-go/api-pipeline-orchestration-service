package model

import (
	"strings"
	"time"
)

const (
	PipelineDraft    = "draft"
	PipelineActive   = "active"
	PipelineDisabled = "disabled"
)

var pipelineTransitions = map[string]map[string]bool{
	PipelineDraft:    {PipelineActive: true, PipelineDisabled: true},
	PipelineActive:   {PipelineDisabled: true, PipelineDraft: true},
	PipelineDisabled: {PipelineActive: true},
}

// Pipeline 表示一个 API 编排流程。
type Pipeline struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func CanTransition(from, to string) bool {
	if m, ok := pipelineTransitions[from]; ok {
		return m[to]
	}
	return false
}

func (p *Pipeline) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.Description = strings.TrimSpace(p.Description)
	if p.Name == "" {
		return NewValidationError("name", "流程名称不能为空")
	}
	if p.Status == "" {
		p.Status = PipelineDraft
	}
	if p.Status != PipelineDraft && p.Status != PipelineActive && p.Status != PipelineDisabled {
		return NewValidationError("status", "流程状态不合法")
	}
	return nil
}

type PipelineFilter struct {
	Status  string
	Keyword string
}

func (f PipelineFilter) Match(p *Pipeline) bool {
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(p.Name), k) {
			return false
		}
	}
	return true
}
