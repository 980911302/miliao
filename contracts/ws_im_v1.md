# 觅聊 WebSocket IM 协议契约（v1）

- **连接端点**：`GET /app/v1/im/ws`
- **鉴权方式**：握手 Header `Authorization: Bearer <app_jwt>`（备选 Query `?token=<app_jwt>`，优先 Header）。服务端校验 `audience="app"`、账号未停用/未注销、`token_version` 一致。
- **在线状态与互踢**：连接建立后在 Redis 维护用户在线态与连接 ID；同端重连可替换旧连接并向旧连接下发 `kick_offline`。

## 1. 统一帧格式（JSON）

```json
{
  "type": "msg_send",
  "seq": "client-uuid-123",
  "ts": 1795428000123,
  "data": {}
}
```

## 2. 上行与下行帧定义（必须与 `server/api/im/v1/ws_protocol.go` 严格一致）

| `type` | 方向 | 说明 | 关键 `data` 字段 |
| :--- | :--- | :--- | :--- |
| `ping` | C -> S | 客户端心跳（建议每 25s） | `{}` |
| `pong` | S -> C | 服务端心跳回包 | `{"serverTs": 1795428000123}` |
| `msg_send` | C -> S | 发送 1v1 私聊文本消息 | `{"clientMsgId":"...","toUserId":1002,"msgType":"text","content":"你好"}` |
| `msg_ack` | S -> C | 发送回执（含敏感词过滤后文本或拒绝原因） | `{"clientMsgId":"...","msgId":5001,"convId":"1001_1002","accepted":true,"code":0,"reason":""}` |
| `msg_deliver` | S -> C | 实时投递消息给在线接收方 | `{"msgId":5001,"convId":"1001_1002","fromUserId":1001,"toUserId":1002,"msgType":"text","content":"你好","sentAt":1795428000}` |
| `msg_read` | C -> S | 标记会话已读清零未读数 | `{"peerUserId":1001,"lastReadMsgId":5001}` |
| `blacklist_blocked` | S -> C | 对方已拉黑发送方，禁止投递 | `{"clientMsgId":"...","toUserId":1002,"code":10901,"message":"已被对方拉黑，消息发送失败"}` |
| `kick_offline` | S -> C | 账号封禁 / 注销 / 异地重连强制下线 | `{"reason":"ACCOUNT_DISABLED","message":"账号已被停用"}` |
| `system_notice` | S -> C | 获赞提醒或系统通知实时角标推送 | `{"category":"like","unreadCount":3,"title":"收到新的点赞"}` |

## 3. 实时风控与离线推送必守规则

1. **禁止跳过鉴权与状态检查**：每次 `msg_send` 必须校验发送方账号未被封禁/停用。
2. **实时双向黑名单拦截（必避旧版坑 #3）**：每次投递前必须实时查询黑名单（`from -> to` 或 `to -> from` 任一方拉黑均拦截并返回 `blacklist_blocked`，拒绝写库或按拒收留痕不投递）。
3. **敏感词过滤**：纯文本经过后台 `app.keywordFiltering` 词库过滤后再落库、入聊天审计日志并投递。
4. **离线推送**：当 `toUserId` 当前无活跃 WebSocket 连接时，异步触发 **华为 Push Kit** 系统通知（用户点击通知直达消息 Tab）。
