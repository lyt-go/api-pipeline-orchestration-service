# API 编排服务（API Orchestration Service）

纯 Go 标准库实现的 API 编排服务，提供下游服务注册、编排流程、调用步骤、执行记录、结果缓存与环境配置等能力，支持将多个下游服务编排为流程并一键执行。服务还包含请求取消、失败重试、批量调度、状态版本和异步日志等运行时组件。零第三方依赖，开箱即跑。

## 运行方式

```bash
cd origin
go run ./cmd/server
# 默认监听 :8080，可用 PORT / ADDR / MAX_PAGE_SIZE / LOG_LEVEL 环境变量覆盖
```

## 目录结构

```
origin/
├── cmd/server/main.go        # 入口
├── internal/
│   ├── app/                  # 依赖装配
│   ├── config/               # 环境变量配置
│   ├── model/                # 领域模型（6 实体）
│   ├── store/                # Store 接口 + 内存实现
│   ├── service/              # 业务逻辑 + 流程执行 + 统计
│   └── handler/              # 路由 + 中间件
└── pkg/                      # httpx / idgen / logger
```

## API 一览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/services` | 注册下游服务 |
| GET | `/api/services` | 分页查询服务（status/keyword） |
| GET | `/api/services/{id}` | 获取服务 |
| PUT | `/api/services/{id}` | 更新服务 |
| DELETE | `/api/services/{id}` | 删除服务 |
| POST | `/api/pipelines` | 创建编排流程 |
| GET | `/api/pipelines` | 分页查询流程（status/keyword） |
| GET | `/api/pipelines/{id}` | 获取流程 |
| PUT | `/api/pipelines/{id}` | 更新流程 |
| POST | `/api/pipelines/{id}/transition` | 推进流程状态机（draft→active/disabled） |
| DELETE | `/api/pipelines/{id}` | 删除流程 |
| POST | `/api/steps` | 添加调用步骤 |
| GET | `/api/steps` | 分页查询步骤（pipeline_id/service_id/method） |
| GET | `/api/steps/{id}` | 获取步骤 |
| PUT | `/api/steps/{id}` | 更新步骤 |
| DELETE | `/api/steps/{id}` | 删除步骤 |
| GET | `/api/invocations` | 分页查询执行记录 |
| GET | `/api/invocations/{id}` | 获取执行记录 |
| DELETE | `/api/invocations/{id}` | 删除执行记录 |
| POST | `/api/caches` | 写入结果缓存 |
| GET | `/api/caches` | 分页查询缓存 |
| GET | `/api/caches/{id}` | 获取缓存 |
| DELETE | `/api/caches/{id}` | 删除缓存 |
| POST | `/api/environments` | 创建环境配置 |
| GET | `/api/environments` | 分页查询环境 |
| GET | `/api/environments/{id}` | 获取环境 |
| PUT | `/api/environments/{id}` | 更新环境 |
| DELETE | `/api/environments/{id}` | 删除环境 |
| POST | `/api/pipelines/{id}/execute` | 执行流程 |
| GET | `/api/stats/overview` | 全局统计概览 |

## 统一响应

```json
{"code":0,"message":"ok","data":{...}}
```

## 核心业务闭环

1. 注册下游服务（`POST /api/services`）。
2. 创建编排流程（`POST /api/pipelines`），通过 `POST /api/pipelines/{id}/transition` 激活为 `active`。
3. 为流程添加按 `order` 排序的调用步骤（`POST /api/steps`）。
4. 调用 `POST /api/pipelines/{id}/execute` 执行流程：按顺序调用各步骤下游服务，任一服务 `down/disabled` 则执行失败，否则成功，并落一条调用记录（running→success/failed）。
5. 查询 `GET /api/stats/overview` 查看全局统计。
