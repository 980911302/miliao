# 觅聊管理端契约入口

`src/api/models.ts`、`routes.ts` 由后端 OpenAPI 自动生成。运行 `make -C ../server openapi` 同步，在仓库根目录运行 `python3 scripts/sync-contracts.py --check` 检查漂移。当前阶段交付接口类型与路由，管理界面在任务 14/15 实现。

管理端只使用独立 Admin JWT：`POST /admin/v1/public/login`。所有管理操作执行实时 RBAC，权限串为 `METHOD /admin/v1/路由模板`，例如 `PUT /admin/v1/configs/{key}`；`*` 为超级管理员。业务成功判断 `code === 0`，失败展示 `message` 并保留 `requestId`。所有金额单位为分，时间戳单位为秒。
