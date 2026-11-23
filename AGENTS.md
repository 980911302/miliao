# 觅聊（MiLiao）项目开发规范与 Codex 工作指令

## 1. 项目定位与需求基准
- **项目名称**：觅聊（HarmonyOS Native 社交 App + Go 后端 + Web 管理后台）
- **权威需求文档**：`docs/产品需求文档.md`（写代码前必须精读对应章节；VibeHub 附件 ID：`att_1qs2m954bprt`）
- **VibeHub 项目**：`project_slug = "觅聊-d30213"`（`project_id = "prj_j45rn9wbjfr4"`）

## 2. 技术栈与目录约定（建议标准布局）
- `server/`：Go `1.27.1` 后端（PostgreSQL 16 + Redis 7 + MinIO + 自研 WebSocket IM），迁移工具 `goose`，Swagger `swag`，Lint `golangci-lint`
- `harmonyos/`：HarmonyOS Native（ArkTS, API 26, `Command Line Tools 26.0.0.865`），使用 `ohpm` / `hvigorw` / `codelinter` / `hdc`
- `admin/`：Web 运营管理后台（Node 22 + `pnpm 12.21.0`）
- `deploy/`：本地开发基础设施（`docker-compose.yml`、`.env`、`.env.example`）

## 3. 本机已就绪的基础设施与凭据
- 数据库 / 缓存 / 对象存储连接参数见 `deploy/.env`（禁止把 `.env` 提交到 Git）：
  - PostgreSQL 16：`127.0.0.1:5432`（库/用户 `miliao`）
  - Redis 7：`127.0.0.1:6379`（已启用密码鉴权）
  - MinIO：`127.0.0.1:9000`（API）/ `:9001`（Console），已创建公开读桶 `miliao-media`
- 工具链已在 `PATH` 中：`go`、`goose`、`swag`、`golangci-lint`、`node`、`pnpm`、`psql`、`redis-cli`、`ohpm`、`hvigorw`、`codelinter`、`hdc`、`docker`

## 4. VibeHub 协作硬规则（必须遵守）
1. 每次开工先调用 `get_me` 和 `get_project_context(project_slug="觅聊-d30213")` 同步最新看板与记忆笔记。
2. 领取任务当场把状态从 `todo` 改为 `doing`；完成开发并自测通过后改为 `review`（写明改动范围、验证方式、commit hash）；验证通过再流转为 `verifying` → `done`（禁止跳级）。
3. 发现阻塞问题或自测缺陷时，在 VibeHub 创建 Bug 并按 `open → in_progress → resolved → verifying → verified` 闭环处理。

## 5. 严禁引入的旧版功能与必避历史坑
- **严禁出现以下已砍掉功能**：漂流瓶、语音自我介绍、金豆按次消费、微信支付、iOS 客户端 / Apple IAP / APNs。
- **核心商业与架构红线**：
  - 支付仅保留「华为 IAP + 支付宝」双渠道与后台动态切流（过审模式 vs 商业化模式）。
  - 必须规避 `docs/产品需求文档.md` 第 9 章列出的 6 个旧版真实线上坑（永久会员销量判定、绑定微信性别字段判断、WebSocket IM 实时双向黑名单拦截与解封接口、越权校验、会员日配额取数逻辑、支付宝验签失败返回值与密钥外置）。
- **禁止硬编码密钥**：所有三方密钥、JWT Secret、数据库/Redis/MinIO 密码必须走环境变量/配置文件，不入库、不入 Git。

## 6. 完成标准（Definition of Done）
- Go 后端改动必须跑通 `go test ./...`、`golangci-lint run` 及真实库/接口联调验证。
- ArkTS 改动必须跑通 `hvigorw` 构建与 `codelinter` 检查。
- Admin 改动必须跑通 `pnpm build` / 类型检查。
- 完成后提交清晰的 Git commit，并同步更新 VibeHub 任务状态与说明。
