# 资源槽位租赁经纪

进程内资源槽位池：分配、续租、释放与等待队列，支持租约 TTL 与优先级排队。

## 环境

- 镜像：`benzhi.Dockerfile` 基于 `golang:1.22`（官方多架构）
- `go.mod` 语言版本：go 1.22

## 标准命令

```bash
go build ./...
go test ./... -count=1
go vet ./...
```
