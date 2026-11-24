import {
  SharedLocation,
  SharedMoment,
  SharedPhoto,
  SharedProfile,
  SharedVideo
} from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { AppIcon, demoAvatarResource, EmptyStateView, TopNavBar, VerifyBadges, VipTierBadges } from '../../components/CommonWidgets';
import { MomentCard } from '../../components/MomentCard';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ClipboardHelper } from '../../core/native/MediaAndClipboardHelper';
import { ApiService } from '../../services/ApiService';
import { AppStore, ChatRouteParam, NavParamId, ReportRouteParam, VideoPlayParam } from '../../state/AppStore';

@ComponentV2
export struct UserDetailPage {
  @Param targetUserId: number = 0;
  private store: AppStore = AppStore.shared();

  @Local profile: SharedProfile | undefined = undefined;
  @Local locations: Array<SharedLocation> = [];
  @Local locationsHidden: boolean = false;
  @Local moments: Array<SharedMoment> = [];
  @Local videos: Array<SharedVideo> = [];
  @Local subTab: number = 0;
  @Local unlockedWechat: string = '';
  @Local unlockedTip: string = '';
  @Local galleryUrl: string = '';
  @Local loading: boolean = true;

  aboutToAppear(): void {
    this.loadAll();
  }

  private async loadAll(): Promise<void> {
    this.loading = true;
    try {
      const detailRes = await ApiService.getUserDetail(this.targetUserId);
      this.profile = detailRes.profile;
      const locRes = await ApiService.getLocationHistory(this.targetUserId);
      this.locationsHidden = locRes.hidden;
      this.locations = locRes.items ? locRes.items : [];
      const momRes = await ApiService.listMoments('all', 1, this.targetUserId);
      this.moments = momRes.items ? momRes.items : [];
      const vidRes = await ApiService.getUserVideos(this.targetUserId, 1);
      this.videos = vidRes.items ? vidRes.items : [];
    } catch (err) {
      await UiUtils.alert(this.getUIContext(), '提示', UiUtils.errorText(err as Error));
      this.store.pathStack.pop();
    } finally {
      this.loading = false;
    }
  }

  private async handleUnlockWechat(): Promise<void> {
    await UiUtils.authorizeAndProceed(this.getUIContext(), 'wechat', this.targetUserId, async () => {
      const res = await ApiService.unlockWechat(this.targetUserId);
      this.unlockedWechat = res.wechat;
      this.unlockedTip = res.afterSaleTip;
      this.store.refreshVip();
      UiUtils.toast(this.getUIContext(), res.consumed ? '微信号解锁成功' : '已为您展示已解锁微信号');
    });
  }

  private async handleFollowToggle(): Promise<void> {
    if (!this.profile) {
      return;
    }
    try {
      if (this.profile.following) {
        await ApiService.unfollowUser(this.targetUserId);
        this.profile.following = false;
        this.profile.mutual = false;
        this.profile.fanCount = Math.max(0, this.profile.fanCount - 1);
      } else {
        await ApiService.followUser(this.targetUserId);
        this.profile.following = true;
        this.profile.fanCount++;
      }
      const snapshot = this.profile;
      this.profile = snapshot;
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private async handleStartChat(): Promise<void> {
    if (!this.profile) {
      return;
    }
    const p = this.profile;
    await UiUtils.authorizeAndProceed(this.getUIContext(), 'chat', p.userId, async () => {
      await ApiService.startConversation(p.userId);
      this.store.pathStack.pushPathByName(
        RouteNames.CHAT_ROOM,
        new ChatRouteParam(p.userId, p.nickname, p.avatar)
      );
    });
  }

  private async handlePlayUserVideo(videoId: number): Promise<void> {
    await UiUtils.authorizeAndProceed(this.getUIContext(), 'video', this.targetUserId, async () => {
      const res = await ApiService.playVideo(videoId);
      this.store.refreshVip();
      this.store.pathStack.pushPathByName(RouteNames.VIDEO_PLAYER, new VideoPlayParam(videoId, res.url, '认证视频'));
    });
  }

  private async openMoreMenu(): Promise<void> {
    try {
      const res = await this.getUIContext().getPromptAction().showDialog({
        title: '操作菜单',
        message: '请选择操作',
        buttons: [
          { text: '取消', color: AppColors.SUBTLE },
          { text: '举报该用户', color: AppColors.PRIMARY },
          { text: '拉黑该用户', color: AppColors.DANGER }
        ]
      });
      if (res.index === 1) {
        this.store.pathStack.pushPathByName(
          RouteNames.REPORT,
          new ReportRouteParam(this.targetUserId, 'user', this.targetUserId)
        );
      } else if (res.index === 2) {
        await ApiService.addBlacklist(this.targetUserId);
        UiUtils.toast(this.getUIContext(), '已加入小黑屋');
        this.store.pathStack.pop();
      }
    } catch (_err) {
      // Dismissed.
    }
  }

  build() {
    NavDestination() {
      Stack({ alignContent: Alignment.Center }) {
        Column() {
          TopNavBar({
            title: this.profile ? this.profile.nickname : '用户主页',
            rightText: this.isSelf() ? '' : '举报/拉黑',
            onBack: () => {
              this.store.pathStack.pop();
            },
            onRightClick: () => {
              this.openMoreMenu();
            }
          })

          if (this.loading && !this.profile) {
            Column() {
              LoadingProgress().width(32).height(32).color(AppColors.PRIMARY)
            }
            .layoutWeight(1)
            .width('100%')
            .justifyContent(FlexAlign.Center)
          } else if (this.profile) {
            Scroll() {
              Column({ space: 12 }) {
                // Immersive Hero Portrait + Floating Top Actions + Album Strip
                Stack({ alignContent: Alignment.BottomStart }) {
                  if (this.profile.avatar.length > 0) {
                    Image(this.profile.avatar)
                      .width('100%')
                      .height(348)
                      .objectFit(ImageFit.Cover)
                      .onClick(() => {
                        if (this.profile && this.profile.avatar.length > 0) {
                          this.galleryUrl = this.profile.avatar;
                        }
                      })
                  } else {
                    Image(demoAvatarResource(this.profile.userId))
                      .width('100%')
                      .height(348)
                      .objectFit(ImageFit.Cover)
                  }

                  Column()
                    .width('100%')
                    .height(140)
                    .linearGradient({
                      direction: GradientDirection.Bottom,
                      colors: [['#00090D16', 0.0], ['#B3090D16', 1.0]]
                    })

                  Row() {
                    VerifyBadges({
                      realPerson: this.profile.realPersonVerified,
                      album: this.profile.albumVerified,
                      video: this.profile.videoVerified
                    })
                    Blank()
                    if (this.profile.photos.length > 0) {
                      Row({ space: 6 }) {
                        ForEach(this.profile.photos.slice(0, 4), (ph: SharedPhoto) => {
                          Image(ph.url)
                            .width(46)
                            .height(46)
                            .borderRadius(10)
                            .border({ width: 1.5, color: '#FFFFFF' })
                            .objectFit(ImageFit.Cover)
                            .onClick(() => {
                              this.galleryUrl = ph.url;
                            })
                        }, (ph: SharedPhoto) => ph.id.toString())
                      }
                    }
                  }
                  .width('100%')
                  .padding({ left: 16, right: 16, bottom: 34 })
                }
                .width('100%')

                // Overlapping Rounded Sheet Card
                Column({ space: 10 }) {
                  Row({ space: 8 }) {
                    Text(this.profile.nickname)
                      .fontSize(23)
                      .fontWeight(FontWeight.Bold)
                      .fontColor(AppColors.INK)
                    VipTierBadges({ vip: this.profile.vip, svip: this.profile.svip })
                    Blank()
                    Text(FormatUtil.formatRelativeOnline(this.profile.online, this.profile.lastActiveAt))
                      .fontSize(12)
                      .fontWeight(FontWeight.Medium)
                      .fontColor(this.profile.online ? AppColors.ONLINE : AppColors.SUBTLE)
                      .backgroundColor(this.profile.online ? '#ECFDF5' : '#F1F5F9')
                      .padding({ left: 8, right: 8, top: 3, bottom: 3 })
                      .borderRadius(10)
                  }
                  .width('100%')

                  Text(`${this.profile.city.length > 0 ? this.profile.city : '未开启定位'} · IP属地 ${this.profile.ipRegion.length > 0 ? this.profile.ipRegion : '未知'}${this.profile.distanceKm !== null ? ' · 距你 ' + FormatUtil.formatDistance(this.profile.distanceKm) : ' · 距离已隐藏'}`)
                    .fontSize(13)
                    .fontColor(AppColors.SUBTLE)
                    .width('100%')

                  if (this.profile.signature.length > 0) {
                    Text(this.profile.signature)
                      .fontSize(14)
                      .lineHeight(20)
                      .fontColor(AppColors.INK)
                      .width('100%')
                  }

                  Row({ space: 22 }) {
                    Text(`关注 ${this.profile.followCount}`).fontSize(13).fontWeight(FontWeight.Medium).fontColor(AppColors.SUBTLE)
                    Text(`粉丝 ${this.profile.fanCount}`).fontSize(13).fontWeight(FontWeight.Medium).fontColor(AppColors.SUBTLE)
                    Text(`获赞 ${this.profile.likeCount}`).fontSize(13).fontWeight(FontWeight.Medium).fontColor(AppColors.SUBTLE)
                  }
                  .width('100%')
                  .padding({ top: 4 })
                }
                .width('100%')
                .padding({ left: 18, right: 18, top: 20, bottom: 16 })
                .margin({ top: -24 })
                .backgroundColor('#FFFFFF')
                .borderRadius({ topLeft: 26, topRight: 26 })

                // 3-tab Switcher (资料 / 动态 / 视频)
                Row() {
                  this.detailTab(0, '资料')
                  this.detailTab(1, `动态 (${this.moments.length})`)
                  this.detailTab(2, `视频 (${this.videos.length})`)
                }
                .width('100%')
                .height(46)
                .backgroundColor('#FFFFFF')

                if (this.subTab === 0) {
                  this.profileInfoTab()
                } else if (this.subTab === 1) {
                  this.momentInfoTab()
                } else {
                  this.videoInfoTab()
                }
              }
              .padding({ bottom: 20 })
            }
            .layoutWeight(1)
            .width('100%')

            // Sticky Bottom CTA Bar
            if (!this.isSelf()) {
              Row({ space: 12 }) {
                Button(this.profile.mutual ? '已互关' : (this.profile.following ? '已关注' : '+ 关注'))
                  .type(ButtonType.Capsule)
                  .height(44)
                  .layoutWeight(1)
                  .backgroundColor(this.profile.following ? '#F1F5F9' : AppColors.PRIMARY_SOFT)
                  .fontColor(this.profile.following ? AppColors.SUBTLE : AppColors.PRIMARY)
                  .onClick(() => {
                    this.handleFollowToggle();
                  })

                Row({ space: 6 }) {
                  AppIcon({ src: $r('app.media.ic_send'), iconSize: 15, tint: '#FFFFFF' })
                  Text('立即私聊')
                    .fontColor('#FFFFFF')
                    .fontWeight(FontWeight.Bold)
                    .fontSize(14)
                }
                .height(44)
                .layoutWeight(2)
                .borderRadius(22)
                .justifyContent(FlexAlign.Center)
                .linearGradient({
                  direction: GradientDirection.Right,
                  colors: [[AppColors.PRIMARY, 0.0], [AppColors.PRIMARY_LIGHT, 1.0]]
                })
                .onClick(() => {
                  this.handleStartChat();
                })
              }
              .width('100%')
              .padding({ left: 16, right: 16, top: 10, bottom: 16 })
              .backgroundColor('#FFFFFF')
              .border({ width: { top: 1 }, color: AppColors.BORDER })
            }
          }
        }
        .width('100%')
        .height('100%')
        .backgroundColor(AppColors.BG)

        if (this.galleryUrl.length > 0) {
          Column() {
            Image(this.galleryUrl)
              .width('100%')
              .height('80%')
              .objectFit(ImageFit.Contain)
            Text('点击关闭预览')
              .fontSize(14)
              .fontColor('#FFFFFF')
              .padding({ top: 16 })
          }
          .width('100%')
          .height('100%')
          .backgroundColor('#E6000000')
          .justifyContent(FlexAlign.Center)
          .onClick(() => {
            this.galleryUrl = '';
          })
        }
      }
      .width('100%')
      .height('100%')
    }
    .hideTitleBar(true)
  }

  private isSelf(): boolean {
    return this.store.me !== undefined && this.store.me.userId === this.targetUserId;
  }

  @Builder
  detailTab(idx: number, title: string) {
    Column({ space: 4 }) {
      Text(title)
        .fontSize(14)
        .fontWeight(this.subTab === idx ? FontWeight.Bold : FontWeight.Normal)
        .fontColor(this.subTab === idx ? AppColors.PRIMARY : AppColors.SUBTLE)
      if (this.subTab === idx) {
        Divider().width(24).strokeWidth(2).color(AppColors.PRIMARY)
      }
    }
    .layoutWeight(1)
    .height('100%')
    .justifyContent(FlexAlign.Center)
    .onClick(() => {
      this.subTab = idx;
    })
  }

  @Builder
  profileInfoTab() {
    if (this.profile) {
      Column({ space: 12 }) {
        // WeChat Card
        Column({ space: 8 }) {
          Row() {
            Column({ space: 3 }) {
              Text(`账号 ID：${this.profile.userId}`)
                .fontSize(12)
                .fontColor(AppColors.MUTED)
              Text(this.unlockedWechat.length > 0 ? `微信号：${this.unlockedWechat}` : `微信号：${this.profile.wechatMasked.length > 0 ? this.profile.wechatMasked : '未绑定'}`)
                .fontSize(16)
                .fontWeight(FontWeight.Bold)
                .fontColor(AppColors.INK)
            }
            .layoutWeight(1)
            .alignItems(HorizontalAlign.Start)

            if (this.unlockedWechat.length > 0) {
              Button('复制微信')
                .type(ButtonType.Capsule)
                .height(34)
                .backgroundColor(AppColors.ONLINE)
                .fontColor('#FFFFFF')
                .fontSize(12)
                .onClick(() => {
                  ClipboardHelper.copyText(this.unlockedWechat);
                  UiUtils.toast(this.getUIContext(), '微信号已复制');
                })
            } else if (!this.isSelf() && this.profile.wechatMasked.length > 0) {
              Button('解锁微信号')
                .type(ButtonType.Capsule)
                .height(34)
                .backgroundColor(AppColors.PRIMARY)
                .fontColor('#FFFFFF')
                .fontSize(12)
                .onClick(() => {
                  this.handleUnlockWechat();
                })
            }
          }
          .width('100%')

          if (this.unlockedTip.length > 0) {
            Text(this.unlockedTip)
              .fontSize(12)
              .fontColor('#B45309')
              .backgroundColor('#FFFBEB')
              .padding(8)
              .borderRadius(8)
              .width('100%')
          }
        }
        .width('100%')
        .padding(14)
        .backgroundColor('#FFFFFF')
        .borderRadius(14)
        .margin({ left: 12, right: 12 })

        // Basic Info Card
        Column({ space: 8 }) {
          Text('基本信息')
            .fontSize(15)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.INK)
            .width('100%')
          Text(`年龄：${this.profile.age}岁  |  性别：${FormatUtil.formatSex(this.profile.sex)}  |  身高：${this.profile.heightCm > 0 ? this.profile.heightCm + 'cm' : '未填写'}`)
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
            .width('100%')
          Text(`职业：${this.profile.occupation.length > 0 ? this.profile.occupation : '保密'}  |  情感：${this.profile.relationship.length > 0 ? this.profile.relationship : '保密'}  |  常驻：${this.profile.city}`)
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
            .width('100%')
        }
        .width('100%')
        .padding(14)
        .backgroundColor('#FFFFFF')
        .borderRadius(14)
        .margin({ left: 12, right: 12 })

        // Portrait Tags
        if (this.profile.portraitTags.length > 0) {
          Column({ space: 8 }) {
            Text('自我画像标签')
              .fontSize(15)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.INK)
              .width('100%')
            Flex({ wrap: FlexWrap.Wrap }) {
              ForEach(this.profile.portraitTags, (tag: string) => {
                Text(tag)
                  .fontSize(12)
                  .fontColor(AppColors.PRIMARY)
                  .backgroundColor(AppColors.PRIMARY_SOFT)
                  .padding({ left: 10, right: 10, top: 5, bottom: 5 })
                  .borderRadius(14)
                  .margin({ right: 8, bottom: 8 })
              }, (tag: string) => tag)
            }
          }
          .width('100%')
          .padding(14)
          .backgroundColor('#FFFFFF')
          .borderRadius(14)
          .margin({ left: 12, right: 12 })
        }

        // Location Footprint History
        Column({ space: 8 }) {
          Text('跨城地点足迹')
            .fontSize(15)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.INK)
            .width('100%')
          if (this.locationsHidden) {
            Text('对方已设置 SVIP 隐私保护（隐藏历史地点足迹）')
              .fontSize(13)
              .fontColor(AppColors.MUTED)
              .width('100%')
          } else if (this.locations.length === 0) {
            Text('暂无跨城足迹记录')
              .fontSize(13)
              .fontColor(AppColors.MUTED)
              .width('100%')
          } else {
            Flex({ wrap: FlexWrap.Wrap }) {
              ForEach(this.locations, (loc: SharedLocation) => {
                Row({ space: 4 }) {
                  AppIcon({ src: $r('app.media.ic_pin'), iconSize: 12, tint: AppColors.PRIMARY })
                  Text(loc.city)
                    .fontSize(12)
                    .fontColor(AppColors.INK)
                }
                .backgroundColor('#F1F5F9')
                .padding({ left: 10, right: 10, top: 6, bottom: 6 })
                .borderRadius(14)
                .margin({ right: 8, bottom: 8 })
              }, (loc: SharedLocation) => loc.city + loc.visitedAt.toString())
            }
          }
        }
        .width('100%')
        .padding(14)
        .backgroundColor('#FFFFFF')
        .borderRadius(14)
        .margin({ left: 12, right: 12 })
      }
      .width('100%')
    }
  }

  @Builder
  momentInfoTab() {
    if (this.moments.length === 0) {
      EmptyStateView({ title: '对方暂无公开动态' })
    } else {
      Column({ space: 10 }) {
        ForEach(this.moments, (m: SharedMoment) => {
          MomentCard({
            item: m,
            onOpenAuthor: () => {},
            onToggleLike: async (id: number, liked: boolean) => {
              if (liked) {
                await ApiService.unlikeMoment(id);
              } else {
                await ApiService.likeMoment(id);
              }
              this.loadAll();
            },
            onSayHi: () => {
              this.handleStartChat();
            },
            onPlayVideo: (url: string) => {
              this.store.pathStack.pushPathByName(RouteNames.VIDEO_PLAYER, new VideoPlayParam(0, url, '动态视频'));
            },
            onReportAuthor: (mid: number, uid: number) => {
              this.store.pathStack.pushPathByName(RouteNames.REPORT, new ReportRouteParam(uid, 'moment', mid));
            }
          })
        }, (m: SharedMoment) => `${m.id}-${m.liked}-${m.likeCount}`)
      }
      .padding({ left: 12, right: 12 })
      .width('100%')
    }
  }

  @Builder
  videoInfoTab() {
    if (this.videos.length === 0) {
      EmptyStateView({ title: '暂无已审核通过的视频' })
    } else {
      Column({ space: 10 }) {
        ForEach(this.videos, (v: SharedVideo) => {
          Row({ space: 12 }) {
            if (v.coverUrl.length > 0) {
              Image(v.coverUrl)
                .width(96)
                .height(72)
                .borderRadius(10)
                .objectFit(ImageFit.Cover)
            } else {
              Column() {
                AppIcon({ src: $r('app.media.ic_video_badge'), iconSize: 22, tint: '#FFFFFF' })
              }
              .width(96)
              .height(72)
              .borderRadius(10)
              .backgroundColor('#0F172A')
              .justifyContent(FlexAlign.Center)
            }

            Column({ space: 4 }) {
              Text(`认证视频 #${v.id}`)
                .fontSize(15)
                .fontWeight(FontWeight.Bold)
                .fontColor(AppColors.INK)
              Text(`上传于 ${FormatUtil.formatUnixDate(v.createdAt)}`)
                .fontSize(12)
                .fontColor(AppColors.MUTED)
            }
            .layoutWeight(1)
            .alignItems(HorizontalAlign.Start)

            Row({ space: 4 }) {
              AppIcon({ src: $r('app.media.ic_play'), iconSize: 12, tint: '#FFFFFF' })
              Text('播放')
                .fontColor('#FFFFFF')
                .fontSize(12)
                .fontWeight(FontWeight.Bold)
            }
            .height(34)
            .padding({ left: 14, right: 14 })
            .borderRadius(17)
            .backgroundColor(AppColors.PRIMARY)
            .onClick(() => {
              this.handlePlayUserVideo(v.id);
            })
          }
          .width('100%')
          .padding(12)
          .backgroundColor('#FFFFFF')
          .borderRadius(12)
        }, (v: SharedVideo) => v.id.toString())
      }
      .padding({ left: 12, right: 12 })
      .width('100%')
    }
  }
}
