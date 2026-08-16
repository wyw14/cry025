# 问题排查复现

## 现象

企业成员邀请请求已超时取消，但服务仍继续写入邀请记录和审计副作用。

## 复现命令

在 Bug 环境执行：

```bash
go test ./internal/application -run '^TestCanceledInviteLeavesNoSideEffects$' -count=1
```

## 观察结果

测试失败并报告 `invite error = <nil>, want deadline exceeded`，说明取消信号没有传递到最终写入链路。

## 根因范围

重点排查 HTTP 中间件、应用服务以及内存/PostgreSQL 仓储间的 `context.Context` 传递和取消后写入保护。
