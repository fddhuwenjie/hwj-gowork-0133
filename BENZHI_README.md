# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0133`
- 项目名称：超低温冻存样本转运跟踪
- 项目说明：超低温冻存样本转运跟踪单进程 Go HTTP JSON 服务

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

评测镜像使用仓库内固定的 `benzhi.Dockerfile`，并通过 `build_benzhi_docker.sh` 构建：

```bash
./build_benzhi_docker.sh hwj-gowork-0133:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0133:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0133:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 超低温冻存样本转运跟踪服务

本项目是一个基于 Go 语言和 SQLite 文件持久化的超低温冻存样本转运跟踪系统。系统管理冻存盒、样本管、转运箱、温度记录仪和交接单，覆盖从样本入库登记到回库复核的完整业务流程。

## 功能特性

- 样本入库登记、冻存盒定位、转运计划制定、温度记录仪绑定、出库交接、途中温度采集、回库复核七步核心业务链。
- 严格的领域状态机和业务规则：样本管必须属于唯一冻存盒、转运箱温度全程在阈值内、交接单双方确认、回库必须扫描盒级条码。
- 真实 SQLite 文件持久化，支持事务、乐观锁、幂等键、审计日志和后台超时补偿任务。
- 提供 HTTP JSON API 和托管的 Web 操作页面。
- 派生查询：近30天温度超限的转运次数与关联样本管数量、尚未回库且超过计划转运时长的转运箱。

## 环境要求

- Go 1.26.5（容器构建使用）或本地 Go 1.21+
- 容器环境固定设置 `GOTOOLCHAIN=local`
- 无外部数据库、消息队列或其他服务依赖

## 构建与运行

### 本地运行

```bash
export PORT=8080
export DB_PATH=./data/cryo.db
mkdir -p ./data
go run ./cmd/server
```

服务启动后：
- 健康检查：`GET /healthz`
- API 根路径：`GET /api/v1`
- 前端页面：`GET /`

### 容器构建（linux/amd64、linux/arm64）

项目已包含 Dockerfile、.dockerignore 和 build_docker.sh，支持多架构构建。请确保已安装 Docker。

```bash
./build_docker.sh
```

脚本将构建适用于 linux/amd64 和 linux/arm64 的镜像。镜像使用固定 Go toolchain go1.26.5，并设置 GOTOOLCHAIN=local。

### 无网络运行验收

1. 构建镜像（需网络下载依赖，构建后可离线运行）
2. 运行容器并挂载本地数据目录：
   ```bash
   docker run -p 8080:8080 -v $PWD/data:/data -e DB_PATH=/data/cryo.db cryotransfer:latest
   ```
3. 容器启动不依赖外部网络，数据库文件持久化在挂载目录中。

## 测试

```bash
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./...
```

测试覆盖领域状态机、事务提交与回滚、复合约束、派生查询以及关闭服务后重新打开同一数据库文件的恢复场景。

## 目录结构

```
.
├── cmd/server/          # 服务入口
├── internal/
│   ├── audit/           # 审计日志
│   ├── background/      # 后台补偿任务
│   ├── config/          # 配置加载
│   ├── domain/          # 领域实体、状态机、业务规则
│   ├── httpapi/         # HTTP 层（路由、处理器、中间件）
│   ├── logging/         # 结构化日志
│   ├── repository/      # 仓储接口
│   └── repository/sqlite/# SQLite 实现
│   └── service/         # 应用服务编排
├── docs/                # 设计文档（可选）
├── go.mod
└── README.md
```

## API 概览

所有 API 均以 `/api/v1` 为前缀，返回统一 JSON 结构。错误响应包含 `code`、`message` 和可选 `details`。

- `POST /api/v1/boxes` 创建冻存盒
- `POST /api/v1/tubes` 创建样本管（入库登记）
- `POST /api/v1/boxes/{id}/locate` 冻存盒定位
- `POST /api/v1/plans` 制定转运计划
- `POST /api/v1/loggers` 创建温度记录仪
- `POST /api/v1/containers/{id}/bind-logger` 绑定温度记录仪
- `POST /api/v1/handovers` 创建交接单
- `POST /api/v1/handovers/{id}/confirm` 交接单确认
- `POST /api/v1/containers/{id}/outbound` 出库交接
- `POST /api/v1/containers/{id}/temperature` 途中温度采集
- `POST /api/v1/containers/{id}/return` 回库复核
- `GET /api/v1/query/temperature-violations` 近30天温度超限统计
- `GET /api/v1/query/overdue-containers` 超时未回库转运箱
- `GET /api/v1/audit-logs` 审计日志查询

详细接口说明参见 `docs/API.md`（如有）。
