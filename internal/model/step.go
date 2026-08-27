package model

import (
	"strings"
	"time"
)

// Step 表示编排流程中的一个调用步骤。
type Step struct {
	ID         string    `json:"id"`
	PipelineID string    `json:"pipeline_id"`
	ServiceID  string    `json:"service_id"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	Order      int       `json:"order"`
	Condition  string    `json:"condition"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

var httpMethods = map[string]bool{
	"GET": true, "POST": true, "PUT": true, "DELETE": true, "PATCH": true, "HEAD": true,
}

func (s *Step) Validate() error {
	s.PipelineID = strings.TrimSpace(s.PipelineID)
	s.ServiceID = strings.TrimSpace(s.ServiceID)
	s.Method = strings.ToUpper(strings.TrimSpace(s.Method))
	s.Path = strings.TrimSpace(s.Path)
	s.Condition = strings.TrimSpace(s.Condition)
	if s.PipelineID == "" {
		return NewValidationError("pipeline_id", "流程 ID 不能为空")
	}
	if s.ServiceID == "" {
		return NewValidationError("service_id", "服务 ID 不能为空")
	}
	if s.Method == "" {
		s.Method = "GET"
	}
	if !httpMethods[s.Method] {
		return NewValidationError("method", "HTTP 方法不合法")
	}
	if s.Path == "" {
		return NewValidationError("path", "调用路径不能为空")
	}
	if s.Order < 0 {
		return NewValidationError("order", "步骤顺序不能为负")
	}
	return nil
}

type StepFilter struct {
	PipelineID string
	ServiceID  string
	Method     string
}

func (f StepFilter) Match(s *Step) bool {
	if f.PipelineID != "" && s.PipelineID != f.PipelineID {
		return false
	}
	if f.ServiceID != "" && s.ServiceID != f.ServiceID {
		return false
	}
	if f.Method != "" && s.Method != strings.ToUpper(f.Method) {
		return false
	}
	return true
}
