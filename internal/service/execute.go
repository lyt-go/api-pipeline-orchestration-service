package service

import (
	"time"

	"apiorchestration/internal/model"
	"apiorchestration/pkg/idgen"
)

// ExecuteResult 表示一次流程执行结果。
type ExecuteResult struct {
	Invocation  *model.Invocation `json:"invocation"`
	Steps       int               `json:"steps"`
	Completed   int               `json:"completed"`
	Failed      bool              `json:"failed"`
	Output      string            `json:"output"`
}

// Execute 执行一个编排流程：按步骤顺序依次调用下游服务，并记录调用结果。
func (s *Service) Execute(pipelineID string) (*ExecuteResult, error) {
	p, err := s.store.GetPipeline(pipelineID)
	if err != nil {
		return nil, err
	}
	if p.Status != model.PipelineActive {
		return nil, model.NewValidationError("status", "只有 active 状态的流程才能执行")
	}

	started := time.Now()
	inv := &model.Invocation{
		ID:         idgen.Hex(),
		PipelineID: pipelineID,
		Status:     model.InvocationRunning,
		StartedAt:  started,
	}
	if err := s.store.CreateInvocation(inv); err != nil {
		return nil, err
	}

	// 收集该流程的步骤并按顺序执行
	steps := make([]*model.Step, 0)
	for _, st := range s.store.ListSteps() {
		if st.PipelineID == pipelineID {
			steps = append(steps, st)
		}
	}
	// 按 Order 排序
	for i := 0; i < len(steps); i++ {
		for j := i + 1; j < len(steps); j++ {
			if steps[j].Order < steps[i].Order {
				steps[i], steps[j] = steps[j], steps[i]
			}
		}
	}

	res := &ExecuteResult{Invocation: inv, Steps: len(steps)}
	output := ""
	failed := false
	for _, st := range steps {
		svc, err := s.store.GetService(st.ServiceID)
		if err != nil {
			failed = true
			output = "步骤缺少下游服务: " + st.ID
			break
		}
		if svc.Status == model.ServiceDown || svc.Status == model.ServiceDisabled {
			failed = true
			output = "下游服务不可用: " + svc.Name
			break
		}
		output += st.Method + " " + st.Path + ";"
		res.Completed++
	}

	finished := time.Now()
	inv.DurationMs = finished.Sub(started).Milliseconds()
	if failed {
		inv.Status = model.InvocationFailed
		inv.ErrorMsg = output
		res.Failed = true
	} else {
		inv.Status = model.InvocationSuccess
		res.Output = output
	}
	inv.FinishedAt = &finished
	if err := s.store.UpdateInvocation(inv); err != nil {
		return nil, err
	}

	s.log.Infof("流程 %s 执行完成，状态 %s，步骤 %d/%d", pipelineID, inv.Status, res.Completed, res.Steps)
	return res, nil
}
