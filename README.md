# 彩纸工坊修复与新生计划

这是一个围绕旧彩纸修复委托的生产级 Go 后端。委托经历收件、分拣、修复、质检、交付，服务提供会话鉴权、角色权限、真实 SQLite 持久化、事务、审计、幂等、乐观锁和可恢复 worker。

## 运行

```bash
APP_DATABASE=paper-rebirth.db go run ./cmd/server
```

存活检查为 `/healthz`，就绪检查为 `/readyz`。`artisan` 负责创建自己的委托，`curator` 负责材料、质检和交付。
