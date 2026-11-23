# 觅聊（MiLiao）项目开发规范与 Codex 工作指令

## 1. 权威文档与 VibeHub 看板
- **产品需求文档**：`docs/产品需求文档.md`（VibeHub 附件：`att_1qs2m954bprt`）
- **开发规范与契约标准（强制遵守）**：`docs/开发规范与契约标准.md`
- **WebSocket IM 协议契约**：`contracts/ws_im_v1.md`（对应强类型定义：`server/api/im/v1/ws_protocol.go`）
- **HTTP OpenAPI 3.0 契约**：`contracts/openapi.json`（由 `cd server && make openapi` 自动导出）
- **VibeHub 项目**：`project_slug = "觅聊-d30213"`（`project_id = "prj_j45rn9wbjfr4"`）

## 2. 技术栈与 GoFrame v2 分层铁律
- **后端框架**：**GoFrame v2（`v2.10.5`）+ PostgreSQL 16 + Redis 7 + MinIO + goose + golangci-lint**
- 严格遵循 **契约先行** 与分层边界：
  1. 先写 `server/migrations/*.sql`（`goose`）→ 执行 `make migrate-up` → 运行 `make gen-dao` 生成 `internal/dao`、`internal/model/entity`、`internal/model/do`（**严禁手改 `internal/dao/internal/*`、`internal/model/do/*`、`internal/model/entity/*`**）。
  2. 先在 `server/internal/consts/errcode.go` 注册业务错误码，禁止散写裸 `errors.New` 或未注册数字码。
  3. 先在 `server/api/<domain>/v1/*.go` 定义 `XxxReq`（含 `g.Meta` 路由/方法/tag/summary、`v:` 校验、`dc:` 说明）与 `XxxRes` → 执行 `make gen`（`gf gen ctrl` + `gf gen service`）→ 执行 `make openapi` 同步 `contracts/openapi.json`。
  4. 业务逻辑**只能写在** `server/internal/logic/<domain>/`，且禁止直接操作 `*ghttp.Request`；`controller` 只做转发，不写业务逻辑与查库。
  5. 双端物理隔离：App 路由统一 `/app/v1/*`，管理端路由统一 `/admin/v1/*`，两套 JWT 密钥与鉴权中间件彻底隔离。
- **鸿蒙端**：HarmonyOS Native（ArkTS, API 26, `ohpm` / `hvigorw` / `codelinter`）放 `harmonyos/`，严格对照 `contracts/openapi.json` 与 `contracts/ws_im_v1.md` 对接。
- **管理后台**：Web Admin（Node 22 + `pnpm`）放 `admin/`。

## 3. 本机环境与凭据注入
- 本地 PostgreSQL / Redis / MinIO 凭据在 `deploy/.env`（禁止提交到 Git，禁止在代码或 `config.yaml` 中硬编码真实密码）。
- 启动后端联调时从 `deploy/.env` 注入环境变量（`POSTGRES_*` / `REDIS_*` / `MINIO_*` / `GF_DATABASE_DEFAULT_LINK`）。

## 4. VibeHub 协作硬规则（必须遵守）
1. 每次开工先调用 `get_me` 和 `get_project_context(project_slug="觅聊-d30213")`。
2. 领任务时立即将状态从 `todo` 改为 `doing`；完成后必须跑通全部门禁再改为 `review`（附改动说明、自测结果与 `commit_hash`）；验证通过再流转 `verifying` → `done`（严禁跳级）。
3. 按任务序号依次推进第一期任务（当前从 `[01/15]` 契约锁定与 `[02/15]` GoFrame 底座开始）。

## 5. 业务红线与必避 6 大历史坑
- **严禁出现已裁撤功能**：漂流瓶、语音自我介绍、金豆按次消费、微信支付、iOS / Apple IAP / APNs。
- **必避 6 个旧版线上坑**（详见 `docs/产品需求文档.md` 第九章）：
  1. 套餐必须使用独立 `is_permanent` 布尔字段，不与销量混用；
  2. 女性绑定微信校验 `sex == female && !is_real_person_verified`；
  3. IM 每次发送消息前实时检查双向黑名单，小黑屋提供移出黑名单接口；
  4. 删除/修改个人资源强校验 `resource.user_id == current_user_id`，管理端 RBAC 独立路由；
  5. VIP / SVIP 每日配额抽离独立等级配置或快照，叠加有效；
  6. 支付宝回调验签失败严格返回 `fail`，华为 IAP 唯一交易号防重放，所有密钥走环境变量/加密配置。

## 6. 提交前必跑门禁（缺一不可）
```bash
cd /data/workspace/miliao/server && make gen && make openapi && make check
```
