# go-slotbroker

资源槽位租赁经纪：维护可租槽位池，支持分配、续租、释放与等待队列。

```bash
go build ./...
go run ./cmd/slotd -addr :8224 -web web
```

管理页：http://127.0.0.1:8224/
