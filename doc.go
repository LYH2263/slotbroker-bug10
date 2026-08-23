// Package slotbroker 提供资源槽位租赁经纪。
//
// 能力概览：
//   - RegisterPool：注册某类资源的槽位池
//   - Acquire：申请槽位，无空闲时进入等待队列
//   - Renew：续租延长 TTL
//   - Release：归还槽位并唤醒等待者
//   - DrainQueue：按优先级分配等待队列
package slotbroker
