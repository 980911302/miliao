import { SharedMembership } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { AppIcon, VerifyBadges, VipTierBadges } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, ChatRouteParam, NavParamId, SocialListParam } from '../../state/AppStore';

@ComponentV2
export struct MineTabView {
  private store: AppStore = AppStore.shared();

  aboutToAppear(): void {
    this.store.refreshMe();
    this.store.refreshVip();
  }

  private membershipSummary(tier: string): string {
    const list: Array<SharedMembership> = this.store.vipStatus.memberships;
    for (let i = 0; i < list.length; i++) {
      if (list[i].tier === tier) {
        return FormatUtil.formatDaysLeft(list[i].expiresAt, list[i].isPermanent);
      }
    }
    return '未开通';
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

  build() {
    Scroll() {
      Column({ space: 12 }) {
        // Profile Header
        Column({ space: 14 }) {
          Row({ space: 14 }) {
            if (this.store.me && this.store.me.avatar.length > 0) {
              Image(this.store.me.avatar)
                .width(68)
                .height(68)
                .borderRadius(34)
                .objectFit(ImageFit.Cover)
            } else {
              Column() {
                Text(this.store.me ? this.store.me.nickname.slice(0, 1) : '我')
                  .fontSize(26)
                  .fontWeight(FontWeight.Bold)
                  .fontColor(AppColors.PRIMARY)
              }
              .width(68)
              .height(68)
              .borderRadius(34)
              .backgroundColor(AppColors.PRIMARY_SOFT)
              .justifyContent(FlexAlign.Center)
            }

            Column({ space: 5 }) {
              Row({ space: 6 }) {
                Text(this.store.me ? this.store.me.nickname : '加载中...')
                  .fontSize(19)
                  .fontWeight(FontWeight.Bold)
                  .fontColor(AppColors.INK)
                if (this.store.me) {
                  VipTierBadges({ vip: this.store.me.vip, svip: this.store.me.svip })
                }
              }

              if (this.store.me) {
                VerifyBadges({
                  realPerson: this.store.me.realPersonVerified,
                  album: this.store.me.albumVerified,
                  video: this.store.me.videoVerified
                })
                Text(`ID:${this.store.me.userId} · ${this.store.me.city}${this.store.me.ipRegion.length > 0 ? ' · IP:' + this.store.me.ipRegion : ''}`)
                  .fontSize(12)
                  .fontColor(AppColors.SUBTLE)
              }
            }
            .layoutWeight(1)
            .alignItems(HorizontalAlign.Start)

            Text('编辑 ›')
              .fontSize(13)
              .fontColor(AppColors.PRIMARY)
              .onClick(() => {
                this.store.pathStack.pushPathByName(RouteNames.EDIT_PROFILE, null);
              })
          }
          .width('100%')

          // Social 4-grid
          Row() {
            this.statCell('关注', this.store.me ? this.store.me.followCount.toString() : '0', 'following')
            this.statCell('粉丝', this.store.me ? this.store.me.fanCount.toString() : '0', 'fans')
            this.statCell('来访记录', '查看', 'visitors')
            this.statCell('互动足迹', '查看', 'interactions')
          }
          .width('100%')
          .padding({ top: 6 })
        }
        .width('100%')
        .padding(16)
        .backgroundColor('#FFFFFF')
        .borderRadius(16)

        // VIP / SVIP Card
        Column({ space: 10 }) {
          Row() {
            Column({ space: 4 }) {
              Text('会员中心 · VIP / SVIP')
                .fontSize(16)
                .fontWeight(FontWeight.Bold)
                .fontColor('#78350F')
              Text(`VIP: ${this.membershipSummary('vip')}  |  SVIP: ${this.membershipSummary('svip')}`)
                .fontSize(12)
                .fontColor('#92400E')
            }
            .layoutWeight(1)
            .alignItems(HorizontalAlign.Start)

            Button(this.store.isMember() ? '续费 / 升级' : '立即开通')
              .type(ButtonType.Capsule)
              .height(34)
              .backgroundColor('#B45309')
              .fontColor('#FFFFFF')
              .fontSize(12)
          }
          .width('100%')

          Row() {
            Text(`今日微信:${this.store.vipStatus.quota.wechatRemaining}`)
              .fontSize(11)
              .fontColor('#78350F')
            Blank()
            Text(`聊天:${this.store.vipStatus.quota.chatRemaining}${this.store.vipStatus.quota.femaleChatRemaining > 0 ? '(女免+' + this.store.vipStatus.quota.femaleChatRemaining + ')' : ''}`)
              .fontSize(11)
              .fontColor('#78350F')
            Blank()
            Text(`视频:${this.store.vipStatus.quota.videoRemaining}`)
              .fontSize(11)
              .fontColor('#78350F')
          }
          .width('100%')
        }
        .width('100%')
        .padding(16)
        .backgroundColor('#FEF3C7')
        .borderRadius(16)
        .onClick(() => {
          this.store.pathStack.pushPathByName(RouteNames.VIP_CENTER, null);
        })

        // Assets & Functions Menu
        Column() {
          this.menuRow($r('app.media.ic_shield_check'), '我的认证', '真人 / 相册 / 视频认证中心', RouteNames.VERIFY_CENTER)
          this.menuRow($r('app.media.ic_tab_chat'), '微信号管理', this.store.me && this.store.me.wechatMasked.length > 0 ? this.store.me.wechatMasked : '未绑定', RouteNames.BIND_WECHAT)
          this.menuRow($r('app.media.ic_gallery_check'), '我的相册', '管理展示照片与相册认证', RouteNames.MY_PHOTOS)
          this.menuRow($r('app.media.ic_video_badge'), '我的视频', '上传与查看个人认证视频', RouteNames.MY_VIDEOS)
          this.menuRow($r('app.media.ic_tab_moment'), '我的动态', '查看与删除本人动态', RouteNames.MY_MOMENTS)
          this.menuRow($r('app.media.ic_tab_invite'), '我的邀约', '查看与删除我的线下邀约', RouteNames.MY_INVITATIONS)
          this.menuRow($r('app.media.ic_sliders'), '小黑屋', '查看黑名单与解除拉黑', RouteNames.BLACKLIST)

          Row() {
            Row({ space: 10 }) {
              AppIcon({ src: $r('app.media.ic_headset'), iconSize: 17, tint: AppColors.PRIMARY })
              Text('官方在线客服')
                .fontSize(15)
                .fontColor(AppColors.INK)
            }
            Blank()
            Text('直连 ›')
              .fontSize(13)
              .fontColor(AppColors.MUTED)
          }
          .width('100%')
          .height(50)
          .padding({ left: 16, right: 16 })
          .border({ width: { bottom: 1 }, color: AppColors.BORDER })
          .onClick(() => {
            this.openCustomerService();
          })

          Row() {
            Row({ space: 10 }) {
              AppIcon({ src: $r('app.media.ic_settings'), iconSize: 17, tint: AppColors.SUBTLE })
              Text('系统与隐私设置')
                .fontSize(15)
                .fontColor(AppColors.INK)
              if (this.store.hasVersionUpdate()) {
                Circle({ width: 8, height: 8 }).fill(AppColors.DANGER)
              }
            }
            Blank()
            Text(this.store.hasVersionUpdate() ? `新版 ${this.store.bootstrap.latestVersion} ›` : '›')
              .fontSize(13)
              .fontColor(this.store.hasVersionUpdate() ? AppColors.DANGER : AppColors.MUTED)
          }
          .width('100%')
          .height(50)
          .padding({ left: 16, right: 16 })
          .onClick(() => {
            this.store.pathStack.pushPathByName(RouteNames.SETTINGS, null);
          })
        }
        .width('100%')
        .backgroundColor('#FFFFFF')
        .borderRadius(16)

        if (this.store.me) {
          Text('预览我的主页')
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
            .padding({ top: 6, bottom: 16 })
            .onClick(() => {
              if (this.store.me) {
                this.store.pathStack.pushPathByName(RouteNames.USER_DETAIL, new NavParamId(this.store.me.userId));
              }
            })
        }
      }
      .padding(14)
      .width('100%')
    }
    .width('100%')
    .height('100%')
    .backgroundColor(AppColors.BG)
  }

  @Builder
  statCell(label: string, val: string, kind: string) {
    Column({ space: 4 }) {
      Text(val)
        .fontSize(16)
        .fontWeight(FontWeight.Bold)
        .fontColor(AppColors.INK)
      Text(label)
        .fontSize(12)
        .fontColor(AppColors.SUBTLE)
    }
    .layoutWeight(1)
    .onClick(() => {
      this.store.pathStack.pushPathByName(RouteNames.SOCIAL_LIST, new SocialListParam(kind));
    })
  }

  @Builder
  menuRow(iconRes: Resource, title: string, subtitle: string, routeName: string) {
    Row() {
      Row({ space: 10 }) {
        AppIcon({ src: iconRes, iconSize: 17, tint: AppColors.PRIMARY })
        Text(title)
          .fontSize(15)
          .fontColor(AppColors.INK)
      }
      Blank()
      Text(`${subtitle} ›`)
        .fontSize(13)
        .fontColor(AppColors.MUTED)
    }
    .width('100%')
    .height(50)
    .padding({ left: 16, right: 16 })
    .border({ width: { bottom: 1 }, color: AppColors.BORDER })
    .onClick(() => {
      this.store.pathStack.pushPathByName(routeName, null);
    })
  }
}
