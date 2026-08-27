package model

import (
	"strings"
	"time"
)

const (
	InvocationRunning = "running"
	InvocationSuccess = "success"
	InvocationFailed  = "failed"
)

var invocationTransitions = map[string]map[string]bool{
	InvocationRunning: {InvocationSuccess: true, InvocationFailed: true},
	InvocationSuccess: {},
	InvocationFailed:  {},
}

// Invocation 表示一次编排流程的执行记录。
type Invocation struct {
	ID         string     `json:"id"`
	PipelineID string     `json:"pipeline_id"`
	Status     string     `json:"status"`
	DurationMs int64      `json:"duration_ms"`
	ErrorMsg   string     `json:"error_msg"`
	StartedAt  time.Time  `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
}

func CanTransitionInvocation(from, to string) bool {
	if m, ok := invocationTransitions[from]; ok {
		return m[to]
	}
	return false
}

func (i *Invocation) Validate() error {
	i.PipelineID = strings.TrimSpace(i.PipelineID)
	if i.PipelineID == "" {
		return NewValidationError("pipeline_id", "流程 ID 不能为空")
	}
	if i.Status == "" {
		i.Status = InvocationRunning
	}
	if i.Status != InvocationRunning && i.Status != InvocationSuccess && i.Status != InvocationFailed {
		return NewValidationError("status", "调用状态不合法")
	}
	if i.DurationMs < 0 {
		return NewValidationError("duration_ms", "耗时不能为负")
	}
	return nil
}

type InvocationFilter struct {
	PipelineID string
	Status     string
}

func (f InvocationFilter) Match(i *Invocation) bool {
	if f.PipelineID != "" && i.PipelineID != f.PipelineID {
		return false
	}
	if f.Status != "" && i.Status != f.Status {
		return false
	}
	return true
}
