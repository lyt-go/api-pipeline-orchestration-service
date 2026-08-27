// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"apiorchestration/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// service 下游服务
	CreateService(s *model.Service) error
	GetService(id string) (*model.Service, error)
	ListServices() []*model.Service
	UpdateService(s *model.Service) error
	DeleteService(id string) error

	// pipeline 编排流程
	CreatePipeline(p *model.Pipeline) error
	GetPipeline(id string) (*model.Pipeline, error)
	ListPipelines() []*model.Pipeline
	UpdatePipeline(p *model.Pipeline) error
	DeletePipeline(id string) error

	// step 流程步骤
	CreateStep(s *model.Step) error
	GetStep(id string) (*model.Step, error)
	ListSteps() []*model.Step
	UpdateStep(s *model.Step) error
	DeleteStep(id string) error

	// invocation 调用记录
	CreateInvocation(i *model.Invocation) error
	GetInvocation(id string) (*model.Invocation, error)
	ListInvocations() []*model.Invocation
	UpdateInvocation(i *model.Invocation) error
	DeleteInvocation(id string) error

	// result_cache 结果缓存
	CreateResultCache(c *model.ResultCache) error
	GetResultCache(id string) (*model.ResultCache, error)
	ListResultCaches() []*model.ResultCache
	DeleteResultCache(id string) error

	// environment 环境配置
	CreateEnvironment(e *model.Environment) error
	GetEnvironment(id string) (*model.Environment, error)
	ListEnvironments() []*model.Environment
	UpdateEnvironment(e *model.Environment) error
	DeleteEnvironment(id string) error
}
