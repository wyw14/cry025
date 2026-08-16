# Bug 复现

## Bug 是什么

同一个刷新令牌能被多个并发请求重复消费，导致一次性轮换语义失效并签发多个新令牌。

## 如何触发

在 Bug 环境执行：

```bash
go test -race ./internal/application -run '^TestRefreshOnlyOneConcurrentRotationSucceeds$' -count=20
```

## 错误信息

并发请求出现多个成功结果，典型错误为 `refresh token rotated 24 times, want exactly 1`。
