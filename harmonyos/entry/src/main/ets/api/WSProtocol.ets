// Generated from server/api/im/v1/ws_protocol.go; SHA-256: 7e8a3a14aa767f4479cce1d088aa281ad302fc19c334b8704dd008324399d58a
export enum WSFrameType {
  WSFramePing = "ping",
  WSFramePong = "pong",
  WSFrameMsgSend = "msg_send",
  WSFrameMsgAck = "msg_ack",
  WSFrameMsgDeliver = "msg_deliver",
  WSFrameMsgRead = "msg_read",
  WSFrameBlacklistBlocked = "blacklist_blocked",
  WSFrameKickOffline = "kick_offline",
  WSFrameSystemNotice = "system_notice",
}
export type WSPayload = WSPingData | WSPongData | WSMsgSendData | WSMsgAckData | WSMsgDeliverData | WSMsgReadData | WSBlacklistBlockedData | WSKickOfflineData | WSSystemNoticeData;
export interface WSFrame {
  type: WSFrameType;
  seq?: string;
  ts: number;
  data: WSPayload;
}
export interface WSPingData {
}
export interface WSPongData {
  serverTs: number;
}
export interface WSMsgSendData {
  clientMsgId: string;
  toUserId: number;
  msgType: string;
  content: string;
}
export interface WSMsgAckData {
  clientMsgId: string;
  msgId?: number;
  convId?: string;
  accepted: boolean;
  code: number;
  reason?: string;
}
export interface WSMsgDeliverData {
  msgId: number;
  convId: string;
  fromUserId: number;
  toUserId: number;
  msgType: string;
  content: string;
  sentAt: number;
}
export interface WSMsgReadData {
  peerUserId: number;
  lastReadMsgId: number;
}
export interface WSBlacklistBlockedData {
  clientMsgId: string;
  toUserId: number;
  code: number;
  message: string;
}
export interface WSKickOfflineData {
  reason: string;
  message: string;
}
export interface WSSystemNoticeData {
  category: string;
  unreadCount: number;
  title: string;
}
