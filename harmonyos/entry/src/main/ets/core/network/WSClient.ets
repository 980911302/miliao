import { webSocket } from '@kit.NetworkKit';
import { ApiRoutes } from '../../api/ApiRoutes';
import {
  WSBlacklistBlockedData,
  WSFrame,
  WSFrameType,
  WSKickOfflineData,
  WSMsgAckData,
  WSMsgDeliverData,
  WSMsgReadData,
  WSMsgSendData,
  WSPingData,
  WSSystemNoticeData
} from '../../api/WSProtocol';
import { AppConfig } from '../../common/AppConfig';
import { StorageService } from '../../common/StorageService';

export interface WSListeners {
  onConnectedChange?: (connected: boolean) => void;
  onAck?: (ack: WSMsgAckData) => void;
  onDeliver?: (msg: WSMsgDeliverData) => void;
  onBlocked?: (blocked: WSBlacklistBlockedData) => void;
  onKickOffline?: (kick: WSKickOfflineData) => void;
  onSystemNotice?: (notice: WSSystemNoticeData) => void;
}

export class WSClient {
  private static instance: WSClient | undefined = undefined;
  private socket: webSocket.WebSocket | undefined = undefined;
  private connected: boolean = false;
  private manualClosed: boolean = false;
  private heartbeatTimer: number = -1;
  private reconnectTimer: number = -1;
  private reconnectAttempt: number = 0;
  private listeners: Set<WSListeners> = new Set<WSListeners>();

  static shared(): WSClient {
    if (!WSClient.instance) {
      WSClient.instance = new WSClient();
    }
    return WSClient.instance;
  }

  addListener(l: WSListeners): void {
    this.listeners.add(l);
  }

  removeListener(l: WSListeners): void {
    this.listeners.delete(l);
  }

  isConnected(): boolean {
    return this.connected;
  }

  connect(): void {
    const token = StorageService.getToken();
    if (token.length === 0) {
      return;
    }
    this.manualClosed = false;
    this.clearReconnect();
    this.closeInternal(false);

    const ws = webSocket.createWebSocket();
    this.socket = ws;

    ws.on('open', (_err, _val) => {
      this.connected = true;
      this.reconnectAttempt = 0;
      this.startHeartbeat();
      this.notifyConnected(true);
    });

    ws.on('message', (_err, raw) => {
      if (typeof raw !== 'string') {
        return;
      }
      this.handleMessage(raw);
    });

    ws.on('close', (_err, _val) => {
      this.connected = false;
      this.stopHeartbeat();
      this.notifyConnected(false);
      if (!this.manualClosed && StorageService.getToken().length > 0) {
        this.scheduleReconnect();
      }
    });

    ws.on('error', (_err) => {
      this.connected = false;
      this.stopHeartbeat();
      this.notifyConnected(false);
      if (!this.manualClosed && StorageService.getToken().length > 0) {
        this.scheduleReconnect();
      }
    });

    const url = StorageService.getWsBaseUrl() + ApiRoutes.GET_APP_V1_IM_WS;
    const headers: Record<string, string> = {
      'Authorization': 'Bearer ' + token
    };
    ws.connect(url, { header: headers }, (_err, _val) => {
      // Connection outcome is handled by 'open' and 'error' listeners.
    });
  }

  disconnect(): void {
    this.manualClosed = true;
    this.clearReconnect();
    this.closeInternal(true);
  }

  sendText(toUserId: number, content: string, clientMsgId: string): boolean {
    const payload: WSMsgSendData = {
      clientMsgId: clientMsgId,
      toUserId: toUserId,
      msgType: 'text',
      content: content
    };
    return this.sendFrame(WSFrameType.WSFrameMsgSend, clientMsgId, payload);
  }

  sendRead(peerUserId: number, lastReadMsgId: number): boolean {
    const payload: WSMsgReadData = {
      peerUserId: peerUserId,
      lastReadMsgId: lastReadMsgId
    };
    return this.sendFrame(WSFrameType.WSFrameMsgRead, 'read-' + Date.now().toString(), payload);
  }

  private sendFrame(frameType: WSFrameType, seq: string, payload: WSMsgSendData | WSMsgReadData | WSPingData): boolean {
    if (!this.socket || !this.connected) {
      return false;
    }
    const frame: WSFrame = {
      type: frameType,
      seq: seq,
      ts: Date.now(),
      data: payload
    };
    try {
      this.socket.send(JSON.stringify(frame), (_err, _val) => {
      });
      return true;
    } catch (_err) {
      return false;
    }
  }

  private handleMessage(raw: string): void {
    let parsed: WSFrame | undefined = undefined;
    try {
      parsed = JSON.parse(raw) as WSFrame;
    } catch (_err) {
      return;
    }
    if (!parsed) {
      return;
    }
    switch (parsed.type) {
      case WSFrameType.WSFrameMsgAck: {
        const ack = parsed.data as WSMsgAckData;
        this.listeners.forEach((l) => {
          if (l.onAck) {
            l.onAck(ack);
          }
        });
        break;
      }
      case WSFrameType.WSFrameMsgDeliver: {
        const msg = parsed.data as WSMsgDeliverData;
        this.listeners.forEach((l) => {
          if (l.onDeliver) {
            l.onDeliver(msg);
          }
        });
        break;
      }
      case WSFrameType.WSFrameBlacklistBlocked: {
        const blocked = parsed.data as WSBlacklistBlockedData;
        this.listeners.forEach((l) => {
          if (l.onBlocked) {
            l.onBlocked(blocked);
          }
        });
        break;
      }
      case WSFrameType.WSFrameKickOffline: {
        const kick = parsed.data as WSKickOfflineData;
        this.manualClosed = true;
        this.closeInternal(false);
        this.listeners.forEach((l) => {
          if (l.onKickOffline) {
            l.onKickOffline(kick);
          }
        });
        break;
      }
      case WSFrameType.WSFrameSystemNotice: {
        const notice = parsed.data as WSSystemNoticeData;
        this.listeners.forEach((l) => {
          if (l.onSystemNotice) {
            l.onSystemNotice(notice);
          }
        });
        break;
      }
      default:
        break;
    }
  }

  private startHeartbeat(): void {
    this.stopHeartbeat();
    this.heartbeatTimer = setInterval(() => {
      const pingData: WSPingData = {};
      this.sendFrame(WSFrameType.WSFramePing, 'hb-' + Date.now().toString(), pingData);
    }, AppConfig.WS_HEARTBEAT_MS);
  }

  private stopHeartbeat(): void {
    if (this.heartbeatTimer >= 0) {
      clearInterval(this.heartbeatTimer);
      this.heartbeatTimer = -1;
    }
  }

  private scheduleReconnect(): void {
    this.clearReconnect();
    const delay = Math.min(30000, 1000 * Math.pow(2, Math.min(this.reconnectAttempt, 4)));
    this.reconnectAttempt++;
    this.reconnectTimer = setTimeout(() => {
      this.connect();
    }, delay);
  }

  private clearReconnect(): void {
    if (this.reconnectTimer >= 0) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = -1;
    }
  }

  private closeInternal(notify: boolean): void {
    this.stopHeartbeat();
    if (this.socket) {
      try {
        this.socket.close({ code: 1000, reason: 'client close' }, (_err, _val) => {
        });
      } catch (_err) {
        // Ignore close error on already dropped sockets.
      }
      this.socket = undefined;
    }
    this.connected = false;
    if (notify) {
      this.notifyConnected(false);
    }
  }

  private notifyConnected(val: boolean): void {
    this.listeners.forEach((l) => {
      if (l.onConnectedChange) {
        l.onConnectedChange(val);
      }
    });
  }
}

export class WSMessageBuilder {
  static makeClientMsgId(): string {
    return 'hm-' + Date.now().toString() + '-' + Math.floor(Math.random() * 100000).toString();
  }
}
