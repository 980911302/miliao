import { SharedConversation } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { AppIcon, BreathingDot, demoAvatarResource, EmptyStateView, VipTierBadges } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { WSClient, WSListeners } from '../../core/network/WSClient';
import { ApiService } from '../../services/ApiService';
import { AppStore, ChatRouteParam } from '../../state/AppStore';

@ComponentV2
export struct MessageTabView {
  private store: AppStore = AppStore.shared();
  @Local conversations: Array<SharedConversation> = [];
  @Local loading: boolean = false;
  private wsListener: WSListeners = {
    onDeliver: () => {
      this.loadConversations();
    },
    onSystemNotice: (notice) => {
      if (notice.category === 'like') {
        this.store.likeUnread = notice.unreadCount;
      }
      this.loadConversations();
    },
    onConnectedChange: (val: boolean) => {
      this.store.wsConnected = val;
    }
  };

  aboutToAppear(): void {
    WSClient.shared().addListener(this.wsListener);
    this.store.wsConnected = WSClient.shared().isConnected();
    this.loadConversations();
  }

  aboutToDisappear(): void {
    WSClient.shared().removeListener(this.wsListener);
  }

  async loadConversations(): Promise<void> {
    this.loading = true;
    try {
      const res = await ApiService.getConversations(1);
      this.conversations = res.items ? res.items : [];
      this.store.unreadTotal = res.unreadTotal;
      const likeRes = await ApiService.getLikeNotifications(1);
      this.store.likeUnread = likeRes.total;
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private async openCustomerService(): Promise<void> {
    try {
      const res = await ApiService.startCustomerService();
      const peer = res.conversation.peer;
      this.store.pathStack.pushPathByName(
        RouteNames.CHAT_ROOM,
        new ChatRouteParam(peer.userId, peer.nickname.length > 0 ? peer.nickname : '官方在线客服', peer.avatar, true)
      );
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private async deleteConv(peerUserId: number): Promise<void> {
    try {
      await ApiService.deleteConversation(peerUserId);
      const next: Array<SharedConversation> = [];
      for (let i = 0; i < this.conversations.length; i++) {
        if (this.conversations[i].peer.userId !== peerUserId) {
          next.push(this.conversations[i]);
        }
      }
      this.conversations = next;
      await this.store.refreshUnread();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  build() {
    Column() {
      Row({ space: 8 }) {
        Text('消息')
          .fontSize(20)
          .fontWeight(FontWeight.Bold)
          .fontColor(AppColors.INK)
        Row({ space: 4 }) {
          if (this.store.wsConnected) {
            BreathingDot()
          } else {
            Circle({ width: 6, height: 6 }).fill(AppColors.MUTED)
          }
          Text(this.store.wsConnected ? '实时在线' : '重连中')
            .fontSize(11)
            .fontWeight(FontWeight.Medium)
            .fontColor(this.store.wsConnected ? AppColors.ONLINE : AppColors.MUTED)
        }
        .backgroundColor(this.store.wsConnected ? '#ECFDF5' : '#F1F5F9')
        .padding({ left: 8, right: 8, top: 3, bottom: 3 })
        .borderRadius(10)

        Blank()

        Row({ space: 4 }) {
          AppIcon({ src: $r('app.media.ic_refresh'), iconSize: 13, tint: AppColors.SUBTLE })
          Text('刷新')
            .fontSize(12)
            .fontColor(AppColors.SUBTLE)
        }
        .backgroundColor('#F6F7FB')
        .padding({ left: 10, right: 10, top: 5, bottom: 5 })
        .borderRadius(13)
        .onClick(() => {
          this.loadConversations();
        })
      }
      .width('100%')
      .height(54)
      .padding({ left: 16, right: 16 })
      .backgroundColor('#FFFFFF')
      .border({ width: { bottom: 1 }, color: AppColors.BORDER })

      if (this.store.bootstrap.notice.length > 0) {
        Row({ space: 8 }) {
          AppIcon({ src: $r('app.media.ic_bell'), iconSize: 15, tint: '#B45309' })
          Text(this.store.bootstrap.notice)
            .fontSize(13)
            .fontColor('#B45309')
            .maxLines(2)
            .layoutWeight(1)
        }
        .width('100%')
        .padding({ left: 16, right: 16, top: 10, bottom: 10 })
        .backgroundColor('#FFFBEB')
      }

      Refresh({ refreshing: this.loading }) {
        List({ space: 8 }) {
          // Fixed notification entries
          ListItem() {
            Row({ space: 12 }) {
              Column({ space: 6 }) {
                Row({ space: 6 }) {
                  AppIcon({ src: $r('app.media.ic_heart_filled'), iconSize: 16, tint: AppColors.PRIMARY })
                  Text('点赞提醒')
                    .fontSize(15)
                    .fontWeight(FontWeight.Medium)
                    .fontColor(AppColors.INK)
                  Blank()
                  if (this.store.likeUnread > 0) {
                    Text(this.store.likeUnread.toString())
                      .fontSize(11)
                      .fontColor('#FFFFFF')
                      .backgroundColor(AppColors.PRIMARY)
                      .padding({ left: 7, right: 7, top: 2, bottom: 2 })
                      .borderRadius(10)
                  }
                }
                .width('100%')
                Text('查看谁赞了我的动态')
                  .fontSize(12)
                  .fontColor(AppColors.MUTED)
                  .width('100%')
              }
              .layoutWeight(1)
              .padding(12)
              .backgroundColor('#FFFFFF')
              .borderRadius(12)
              .onClick(() => {
                this.store.likeUnread = 0;
                this.store.pathStack.pushPathByName(RouteNames.LIKE_NOTIFICATIONS, null);
              })

              Column({ space: 6 }) {
                Row({ space: 6 }) {
                  AppIcon({ src: $r('app.media.ic_bell'), iconSize: 16, tint: '#0284C7' })
                  Text('消息助手')
                    .fontSize(15)
                    .fontWeight(FontWeight.Medium)
                    .fontColor(AppColors.INK)
                }
                .width('100%')
                Text('系统审核与平台通知')
                  .fontSize(12)
                  .fontColor(AppColors.MUTED)
                  .width('100%')
              }
              .layoutWeight(1)
              .padding(12)
              .backgroundColor('#FFFFFF')
              .borderRadius(12)
              .onClick(() => {
                this.store.pathStack.pushPathByName(RouteNames.SYSTEM_NOTIFICATIONS, null);
              })
            }
            .width('100%')
          }

          ListItem() {
            Row({ space: 12 }) {
              Row() {
                AppIcon({ src: $r('app.media.ic_headset'), iconSize: 20, tint: AppColors.PRIMARY })
              }
              .width(38)
              .height(38)
              .borderRadius(19)
              .backgroundColor(AppColors.PRIMARY_SOFT)
              .justifyContent(FlexAlign.Center)
              Column({ space: 2 }) {
                Text('官方在线客服')
                  .fontSize(15)
                  .fontWeight(FontWeight.Medium)
                  .fontColor(AppColors.INK)
                Text('会员权益、加微信售后退次、违规举报咨询')
                  .fontSize(12)
                  .fontColor(AppColors.SUBTLE)
              }
              .layoutWeight(1)
              .alignItems(HorizontalAlign.Start)
              Text('咨询 ›')
                .fontSize(13)
                .fontColor(AppColors.PRIMARY)
            }
            .width('100%')
            .padding(14)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .onClick(() => {
              this.openCustomerService();
            })
          }

          if (this.conversations.length === 0) {
            ListItem() {
              EmptyStateView({ title: '暂无私聊会话', subtitle: '去首页、发现或邀约页主动打个招呼吧' })
            }
          } else {
            ForEach(this.conversations, (conv: SharedConversation) => {
              ListItem() {
                Row({ space: 12 }) {
                  Stack({ alignContent: Alignment.BottomEnd }) {
                    if (conv.peer.avatar.length > 0) {
                      Image(conv.peer.avatar)
                        .width(48)
                        .height(48)
                        .borderRadius(24)
                        .objectFit(ImageFit.Cover)
                    } else {
                      Image(demoAvatarResource(conv.peer.userId))
                        .width(48)
                        .height(48)
                        .borderRadius(24)
                        .objectFit(ImageFit.Cover)
                    }
                    Circle({ width: 10, height: 10 })
                      .fill(conv.peer.online ? AppColors.ONLINE : '#CBD5E1')
                      .border({ width: 1.5, color: '#FFFFFF', radius: 5 })
                  }

                  Column({ space: 4 }) {
                    Row({ space: 6 }) {
                      Text(conv.peer.nickname.length > 0 ? conv.peer.nickname : `用户${conv.peer.userId}`)
                        .fontSize(15)
                        .fontWeight(FontWeight.Bold)
                        .fontColor(AppColors.INK)
                      VipTierBadges({ vip: conv.peer.vip, svip: conv.peer.svip })
                      Blank()
                      Text(FormatUtil.formatUnixDateTime(conv.lastMessageAt))
                        .fontSize(11)
                        .fontColor(AppColors.MUTED)
                    }
                    .width('100%')

                    Row() {
                      Text(conv.lastContent.length > 0 ? conv.lastContent : '点击进入聊天')
                        .fontSize(13)
                        .fontColor(AppColors.SUBTLE)
                        .maxLines(1)
                        .textOverflow({ overflow: TextOverflow.Ellipsis })
                        .layoutWeight(1)

                      if (conv.unreadCount > 0) {
                        Text(conv.unreadCount.toString())
                          .fontSize(11)
                          .fontColor('#FFFFFF')
                          .backgroundColor(AppColors.PRIMARY)
                          .padding({ left: 6, right: 6, top: 2, bottom: 2 })
                          .borderRadius(10)
                      }
                    }
                    .width('100%')
                  }
                  .layoutWeight(1)
                }
                .width('100%')
                .padding(12)
                .backgroundColor('#FFFFFF')
                .borderRadius(12)
                .onClick(() => {
                  this.store.pathStack.pushPathByName(
                    RouteNames.CHAT_ROOM,
                    new ChatRouteParam(conv.peer.userId, conv.peer.nickname, conv.peer.avatar)
                  );
                })
              }
              .swipeAction({ end: this.deleteSwipeButton(conv.peer.userId) })
            }, (conv: SharedConversation) => `${conv.convId}-${conv.unreadCount}-${conv.lastMessageAt}`)
          }
        }
        .padding(12)
        .width('100%')
        .height('100%')
      }
      .onRefreshing(() => {
        this.loadConversations();
      })
      .layoutWeight(1)
      .width('100%')
    }
    .width('100%')
    .height('100%')
    .backgroundColor(AppColors.BG)
  }

  @Builder
  deleteSwipeButton(peerUserId: number) {
    Button('删除')
      .backgroundColor(AppColors.DANGER)
      .fontColor('#FFFFFF')
      .width(72)
      .height('100%')
      .onClick(() => {
        this.deleteConv(peerUserId);
      })
  }
}
