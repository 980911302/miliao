import { SharedMessage } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { StorageService } from '../../common/StorageService';
import { TopNavBar } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { WSClient, WSListeners, WSMessageBuilder } from '../../core/network/WSClient';
import { ApiService } from '../../services/ApiService';
import { AppStore, NavParamId, ReportRouteParam } from '../../state/AppStore';

@ComponentV2
export struct ChatRoomPage {
  @Param peerUserId: number = 0;
  @Param peerNickname: string = '私聊';
  @Param peerAvatar: string = '';
  @Param isCustomerService: boolean = false;

  private store: AppStore = AppStore.shared();
  private scroller: Scroller = new Scroller();
  @Local messages: Array<SharedMessage> = [];
  @Local hasMore: boolean = false;
  @Local inputText: string = '';
  @Local loading: boolean = false;
  private pendingMap: Map<string, number> = new Map<string, number>();

  private wsListener: WSListeners = {
    onAck: (ack) => {
      const idx = this.pendingMap.get(ack.clientMsgId);
      if (ack.accepted) {
        if (idx !== undefined && idx >= 0 && idx < this.messages.length && ack.msgId) {
          this.messages[idx].id = ack.msgId;
          const next = this.messages.slice();
          this.messages = next;
        }
        this.pendingMap.delete(ack.clientMsgId);
      } else if (ack.code !== 0) {
        UiUtils.toast(this.getUIContext(), ack.reason ? ack.reason : '消息发送失败');
      }
    },
    onDeliver: (msg) => {
      if (msg.fromUserId !== this.peerUserId) {
        return;
      }
      const next = this.messages.slice();
      next.push({
        id: msg.msgId,
        convId: msg.convId,
        fromUserId: msg.fromUserId,
        toUserId: msg.toUserId,
        msgType: msg.msgType,
        content: msg.content,
        sentAt: msg.sentAt
      });
      this.messages = next;
      WSClient.shared().sendRead(this.peerUserId, msg.msgId);
      ApiService.markConversationRead(this.peerUserId, msg.msgId).catch(() => {});
      setTimeout(() => {
        this.scroller.scrollEdge(Edge.Bottom);
      }, 60);
    },
    onBlocked: (blocked) => {
      if (blocked.toUserId === this.peerUserId) {
        UiUtils.toast(this.getUIContext(), blocked.message);
      }
    }
  };

  aboutToAppear(): void {
    WSClient.shared().addListener(this.wsListener);
    if (!WSClient.shared().isConnected()) {
      WSClient.shared().connect();
    }
    this.loadHistory(true);
  }

  aboutToDisappear(): void {
    WSClient.shared().removeListener(this.wsListener);
    this.store.refreshUnread();
  }

  private async loadHistory(initial: boolean): Promise<void> {
    if (this.loading) {
      return;
    }
    this.loading = true;
    const beforeId = !initial && this.messages.length > 0 ? this.messages[0].id : 0;
    try {
      const res = await ApiService.getHistoryMessages(this.peerUserId, beforeId);
      this.hasMore = res.hasMore;
      const incoming = res.items ? res.items : [];
      // Backend returns newest-first or chronological; sort ascending by id to display naturally top-to-bottom.
      incoming.sort((a: SharedMessage, b: SharedMessage) => a.id - b.id);
      this.messages = initial ? incoming : incoming.concat(this.messages);
      if (initial && this.messages.length > 0) {
        const lastId = this.messages[this.messages.length - 1].id;
        await ApiService.markConversationRead(this.peerUserId, lastId);
        WSClient.shared().sendRead(this.peerUserId, lastId);
        this.store.refreshUnread();
        setTimeout(() => {
          this.scroller.scrollEdge(Edge.Bottom);
        }, 80);
      }
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private sendCurrentMessage(): void {
    const text = this.inputText.trim();
    if (text.length === 0) {
      return;
    }
    if (!WSClient.shared().isConnected()) {
      WSClient.shared().connect();
      UiUtils.toast(this.getUIContext(), '即时通讯连接恢复中，请稍后重发');
      return;
    }
    const clientMsgId = WSMessageBuilder.makeClientMsgId();
    const myId = this.store.me ? this.store.me.userId : StorageService.getUserId();
    const optimistic: SharedMessage = {
      id: Date.now(),
      convId: '',
      fromUserId: myId,
      toUserId: this.peerUserId,
      msgType: 'text',
      content: text,
      sentAt: Math.floor(Date.now() / 1000)
    };
    const next = this.messages.slice();
    const insertedIdx = next.length;
    next.push(optimistic);
    this.messages = next;
    this.pendingMap.set(clientMsgId, insertedIdx);
    this.inputText = '';
    WSClient.shared().sendText(this.peerUserId, text, clientMsgId);
    setTimeout(() => {
      this.scroller.scrollEdge(Edge.Bottom);
    }, 60);
  }

  private async openPeerMenu(): Promise<void> {
    if (this.isCustomerService) {
      return;
    }
    try {
      const res = await this.getUIContext().getPromptAction().showDialog({
        title: this.peerNickname,
        message: '快捷操作',
        buttons: [
          { text: '取消', color: AppColors.SUBTLE },
          { text: '查看对方主页', color: AppColors.INK },
          { text: '拉黑 / 举报', color: AppColors.DANGER }
        ]
      });
      if (res.index === 1) {
        this.store.pathStack.pushPathByName(RouteNames.USER_DETAIL, new NavParamId(this.peerUserId));
      } else if (res.index === 2) {
        this.store.pathStack.pushPathByName(
          RouteNames.REPORT,
          new ReportRouteParam(this.peerUserId, 'message', this.peerUserId)
        );
      }
    } catch (_err) {
      // Dismissed.
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: this.peerNickname,
          rightText: this.isCustomerService ? '' : '主页/风控',
          onBack: () => {
            this.store.pathStack.pop();
          },
          onRightClick: () => {
            this.openPeerMenu();
          }
        })

        if (this.hasMore) {
          Text('点击加载更早聊天记录')
            .fontSize(12)
            .fontColor(AppColors.PRIMARY)
            .padding({ top: 8, bottom: 8 })
            .onClick(() => {
              this.loadHistory(false);
            })
        }

        Scroll(this.scroller) {
          Column({ space: 12 }) {
            ForEach(this.messages, (msg: SharedMessage) => {
              this.messageBubble(msg)
            }, (msg: SharedMessage, idx: number) => `${idx}-${msg.id}-${msg.sentAt}`)
          }
          .padding(14)
          .width('100%')
        }
        .layoutWeight(1)
        .width('100%')

        Row({ space: 10 }) {
          TextInput({ placeholder: '输入消息内容...', text: this.inputText })
            .height(42)
            .backgroundColor('#F1F5F9')
            .borderRadius(21)
            .padding({ left: 16, right: 16 })
            .layoutWeight(1)
            .onChange((v: string) => {
              this.inputText = v;
            })
            .onSubmit(() => {
              this.sendCurrentMessage();
            })

          Button('发送')
            .type(ButtonType.Capsule)
            .height(40)
            .backgroundColor(AppColors.PRIMARY)
            .fontColor('#FFFFFF')
            .onClick(() => {
              this.sendCurrentMessage();
            })
        }
        .width('100%')
        .padding({ left: 12, right: 12, top: 8, bottom: 14 })
        .backgroundColor('#FFFFFF')
        .border({ width: { top: 1 }, color: AppColors.BORDER })
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
    }
    .hideTitleBar(true)
  }

  @Builder
  messageBubble(msg: SharedMessage) {
    Column({ space: 4 }) {
      Text(FormatUtil.formatUnixDateTime(msg.sentAt))
        .fontSize(10)
        .fontColor(AppColors.MUTED)
        .width('100%')
        .textAlign(TextAlign.Center)

      if (msg.fromUserId === this.peerUserId) {
        Row({ space: 8 }) {
          if (this.peerAvatar.length > 0) {
            Image(this.peerAvatar).width(36).height(36).borderRadius(18).objectFit(ImageFit.Cover)
          }
          Text(msg.content)
            .fontSize(14)
            .lineHeight(20)
            .fontColor(AppColors.INK)
            .backgroundColor('#FFFFFF')
            .padding({ left: 14, right: 14, top: 10, bottom: 10 })
            .borderRadius({ topLeft: 18, topRight: 18, bottomLeft: 4, bottomRight: 18 })
            .shadow({ radius: 6, color: '#0A0F172A', offsetY: 2 })
            .constraintSize({ maxWidth: '74%' })
          Blank()
        }
        .width('100%')
        .transition(TransitionEffect.OPACITY.combine(TransitionEffect.translate({ y: 8 })))
      } else {
        Row() {
          Blank()
          Text(msg.content)
            .fontSize(14)
            .lineHeight(20)
            .fontColor('#FFFFFF')
            .linearGradient({
              direction: GradientDirection.Right,
              colors: [[AppColors.PRIMARY, 0.0], [AppColors.PRIMARY_LIGHT, 1.0]]
            })
            .padding({ left: 14, right: 14, top: 10, bottom: 10 })
            .borderRadius({ topLeft: 18, topRight: 18, bottomLeft: 18, bottomRight: 4 })
            .shadow({ radius: 8, color: '#26FF4D6D', offsetY: 3 })
            .constraintSize({ maxWidth: '74%' })
        }
        .width('100%')
        .transition(TransitionEffect.OPACITY.combine(TransitionEffect.translate({ y: 8 })))
      }
    }
    .width('100%')
  }
}
