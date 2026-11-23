# 觅聊 HarmonyOS 契约入口

目标为 HarmonyOS Native ArkTS / API 26。`entry/src/main/ets/api/Models.ets`、`ApiRoutes.ets` 由 `contracts/openapi.json` 自动生成；运行 `make -C ../server openapi` 更新。当前阶段交付接口类型与路由，各页面与原生三方 Kit 随任务 03–15 实现，尚未建立可运行的应用工程。

App 登录使用独立 App JWT；请求带 `Authorization: Bearer <token>`。公共登录注册请求传 `deviceId`，可选 `X-Device-ID` 必须与之相同。HTTP 接口响应为 `Envelope<T>`，以 `code` 判断结果；WS 帧继续以 `contracts/ws_im_v1.md` 为准。金额为分、HTTP 时间戳为秒，WS 帧外层 `ts` 为毫秒。

媒体先申请签名、按返回 headers 直传、调用 complete。保存资源必须使用 complete 返回的审核后 `objectKey`；签名阶段的 `objectKey` 仅为暂存键。临时 URL 不作为数据库资源标识。
