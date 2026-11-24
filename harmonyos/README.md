# 觅聊 HarmonyOS 原生客户端工程（ArkTS / API 26）

本目录为觅聊第一期 HarmonyOS Stage 模型原生客户端工程，严格对齐 `contracts/openapi.json`（`entry/src/main/ets/api/{Models,ApiRoutes}.ets`）与 `contracts/ws_im_v1.md`（`WSProtocol.ets`），禁止手改 `ets/api/*` 自动生成契约文件。

## 目录结构

- `entry/src/main/ets/api/`：由 `scripts/sync-contracts.py` 生成的强类型 DTO、路由常量与 WS 协议帧。
- `entry/src/main/ets/common/`：`AppConfig`、持久化存储 `StorageService`（`preferences`）、格式化与路径工具 `FormatUtil`。
- `entry/src/main/ets/core/network/`：`HttpClient`（App JWT 隔离与统一 `Envelope<T>`）、`MediaUploader`（预签名 -> 直传 PUT -> `complete` 不可覆盖键）、`WSClient`（WebSocket 长连接、25s 心跳、断线重连、互踢与实时黑名单拦截）。
- `entry/src/main/ets/core/native/`：系统相册/剪贴板（`MediaLibraryKit` / `BasicServicesKit`）、GPS 定位与华为 Push（`LocationKit` / `PushKit`）、活体认证与华为 IAP / 支付宝跳转（`VisionKit` / `IAPKit` / `ImageKit`）。
- `entry/src/main/ets/services/ApiService.ets` & `state/AppStore.ets`：强类型全量接口调用与 `@ObservedV2` 全局响应式状态（支持后台过审/商业化热切换与动态支付切流）。
- `entry/src/main/ets/pages/`：登录/注册/重置密码、两步引导、5 大底部 Tab（首页/发现/旅游邀约/消息/我的）、用户主页详情（含解锁微信与地点足迹）、动态与邀约发布、1v1 私聊 IM、认证中心、相册/视频/黑名单/举报/VIP 会员中心及隐私设置。
- `entry/src/test/`：`@ohos/hypium` 单元测试套件（契约校验、格式化、查询拼接与版本更新状态）。

## 构建与检查（Command Line Tools 26.0.0 / hvigor 6.26.9）

```bash
cd harmonyos
ohpm install --all
hvigorw assembleHap --no-daemon
hvigorw default@UnitTestArkTS --no-daemon
codelinter -c code-linter.json5 .
```

说明：接入端到端本地调试服务时，可在登录页右上角「服务地址」或「设置 → 开发调试服务地址」中填写运行中的 Go 后端地址（默认 `http://127.0.0.1:8000`）。
