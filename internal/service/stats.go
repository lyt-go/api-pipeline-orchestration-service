package service

// StatsOverview 汇总 API 编排服务的统计指标。
type StatsOverview struct {
	TotalServices      int            `json:"total_services"`
	ServicesByStatus   map[string]int `json:"services_by_status"`
	TotalPipelines     int            `json:"total_pipelines"`
	PipelinesByStatus  map[string]int `json:"pipelines_by_status"`
	TotalSteps         int            `json:"total_steps"`
	TotalInvocations   int            `json:"total_invocations"`
	InvocationsByStatus map[string]int `json:"invocations_by_status"`
	TotalCaches        int            `json:"total_caches"`
	TotalEnvironments  int            `json:"total_environments"`
}

// Stats 计算全局统计指标。
func (s *Service) Stats() *StatsOverview {
	services := s.store.ListServices()
	pipelines := s.store.ListPipelines()
	steps := s.store.ListSteps()
	invocations := s.store.ListInvocations()
	caches := s.store.ListResultCaches()
	envs := s.store.ListEnvironments()

	ov := &StatsOverview{
		TotalServices:       len(services),
		ServicesByStatus:    make(map[string]int),
		TotalPipelines:      len(pipelines),
		PipelinesByStatus:   make(map[string]int),
		TotalSteps:          len(steps),
		TotalInvocations:    len(invocations),
		InvocationsByStatus: make(map[string]int),
		TotalCaches:         len(caches),
		TotalEnvironments:   len(envs),
	}
	for _, svc := range services {
		ov.ServicesByStatus[svc.Status]++
	}
	for _, p := range pipelines {
		ov.PipelinesByStatus[p.Status]++
	}
	for _, i := range invocations {
		ov.InvocationsByStatus[i.Status]++
	}
	return ov
}
