# Bug 复现

## Bug 是什么

访客预约的可见性规则没有在检索、动态和统计读取入口统一执行，企业成员可能看到或推断无权访问的预约。

## 如何触发

在 Bug 环境执行：

```bash
go test ./internal/application -run '^TestEnterpriseViewsRespectVisitVisibility$' -count=20
```

## 错误信息

20 次均失败，典型错误为 `search leaked or hid visits: got 3, want 2`；私有预约同时污染活动流和统计。
