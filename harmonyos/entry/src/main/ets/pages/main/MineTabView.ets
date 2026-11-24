import { SharedMembership } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { AppIcon, demoAvatarResource, VerifyBadges, VipTierBadges } from '../../components/CommonWidgets';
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
              Image(demoAvatarResource(this.store.me ? this.store.me.userId : 1))
                .width(68)
                .height(68)
                .borderRadius(34)
                .objectFit(ImageFit.Cover)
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

        // Obsidian-Gold VIP / SVIP & Quota Card
        Column({ space: 12 }) {
          Row() {
            Column({ space: 4 }) {
              Row({ space: 6 }) {
                AppIcon({ src: $r('app.media.ic_crown'), iconSize: 15, tint: AppColors.SVIP_GOLD })
                Text('会员中心 · VIP / SVIP')
                  .fontSize(16)
                  .fontWeight(FontWeight.Bold)
                  .fontColor(AppColors.SVIP_GOLD)
              }
              Text(`VIP: ${this.membershipSummary('vip')}  ｜  SVIP: ${this.membershipSummary('svip')}`)
                .fontSize(11)
                .fontColor('#D6D3D1')
            }
            .layoutWeight(1)
            .alignItems(HorizontalAlign.Start)

            Text(this.store.isMember() ? '续费 / 升级' : '立即开通')
              .fontSize(12)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.SVIP_DARK)
              .backgroundColor(AppColors.SVIP_GOLD)
              .padding({ left: 12, right: 12, top: 6, bottom: 6 })
              .borderRadius(14)
          }
          .width('100%')

          Row() {
            Text(`今日微信:${this.store.vipStatus.quota.wechatRemaining}`)
              .fontSize(11)
              .fontWeight(FontWeight.Medium)
              .fontColor(AppColors.SVIP_GOLD)
            Blank()
            Text(`私信:${this.store.vipStatus.quota.chatRemaining}${this.store.vipStatus.quota.femaleChatRemaining > 0 ? '(女免+' + this.store.vipStatus.quota.femaleChatRemaining + ')' : ''}`)
              .fontSize(11)
              .fontWeight(FontWeight.Medium)
              .fontColor(AppColors.SVIP_GOLD)
            Blank()
            Text(`视频:${this.store.vipStatus.quota.videoRemaining}`)
              .fontSize(11)
              .fontWeight(FontWeight.Medium)
              .fontColor(AppColors.SVIP_GOLD)
          }
          .width('100%')
          .padding({ top: 8 })
          .border({ width: { top: 0.5 }, color: '#33F6D365' })
        }
        .width('100%')
        .padding(16)
        .backgroundColor(AppColors.SVIP_DARK)
        .border({ width: 1, color: '#66F6D365' })
        .borderRadius(18)
        .shadow({ radius: 14, color: '#1A0F172A', offsetY: 4 })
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
