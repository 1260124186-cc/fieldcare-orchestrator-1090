# fieldcare-orchestrator__005 Docker 交付说明

基于 Go 实现的设施维护编排 CLI 服务，一款后端命令行服务，处理设备维护登记、服务排程、完工回执和风险摘要。

## 项目概览
- FieldCare Orchestrator helps maintenance coordinators register equipment maintenance requests, build accountable work plans, record technician completion notes, and inspect operati
- Go module: `github.com/1260124186-cc/fieldcare-orchestrator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/fieldcare
```

## Docker 构建

```bash
./build_benzhi_docker.sh fieldcare-orchestrator__005-benzhi linux/amd64
docker run --rm -it fieldcare-orchestrator__005-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
