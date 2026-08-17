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

## 项目简介
本项目是一个使用 Go 语言和 SQLite 实现的超低温冻存样本转运跟踪服务。系统管理冻存盒、样本管、转运箱、温度记录仪、交接单等实体，并整合保温材料批次、容器预冷任务、路线节点、校准证书、超温处置单和返库复位记录。支持样本入库登记、冻存盒定位、转运计划制定、温度记录仪绑定、出库交接、途中温度采集、回库复核等核心业务。

## 功能特性
- 实体建模：8 个核心业务实体 + 规则版本、执行批次、异常事件、复核任务、审计记录、后台任务等辅助实体
- 状态机：转运箱、交接单、样本管等拥有 5 至 8 个合法状态，支持非法转换校验
- 业务规则：10+ 跨实体规则，如样本管唯一归属、温度记录仪阈值监控、交接双方确认、回库盒级条码扫描等
- 事务性多实体用例：出库交接、回库复核、超温处置等 4 个以上事务场景
- 派生查询：近 30 天温度超限转运次数与关联样本管数量、尚未回库且超时转运箱列表
- 幂等提交、版本冲突处理、批量操作部分失败、后台任务重试、审计追踪、分页过滤排序
- SQLite 文件持久化，支持进程重启数据恢复
- HTTP JSON API，统一错误格式，结构化日志，context 传播，优雅关闭
- 前端页面由 Go HTTP 服务托管，提供核心业务操作和查询界面

## 技术栈
- Go 1.21+ (实际工具链 go1.26.5)
- SQLite (github.com/mattn/go-sqlite3)
- 标准库 net/http, database/sql

## 构建与运行
```bash
go build ./...
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
```

服务默认监听 `:8080`，可通过环境变量 `PORT` 和 `DB_PATH` 配置。

### 启动服务
```bash
PORT=8080 DB_PATH=./cryo.db go run ./cmd/server
```

### 前端页面
访问 `http://localhost:8080/` 即可看到业务操作页面。

## Docker 构建
项目包含 `Dockerfile` 和 `build_docker.sh`（已存在于仓库固定环境），支持 linux/amd64 和 linux/arm64 多架构构建。

构建命令：
```bash
./build_docker.sh
```

## 验收要点
- 所有 HTTP 接口返回 JSON 格式，错误统一为 `{"error": "..."}`
- 核心业务不依赖外部服务，SQLite 文件默认 `cryo.db`
- 关闭进程后重新启动，使用同一 DB 文件可恢复数据
- 测试覆盖领域状态机、服务流程、SQLite Repository、HTTP Handler、事务回滚、非法状态转换、并发竞态、数据库重开恢复及边界失败路径
