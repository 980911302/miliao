import { SharedMoment, SharedNews } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { AppIcon, EmptyStateView } from '../../components/CommonWidgets';
import { MomentCard } from '../../components/MomentCard';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, ChatRouteParam, NavParamId, ReportRouteParam, VideoPlayParam } from '../../state/AppStore';

@ComponentV2
export struct MomentTabView {
  @Local store: AppStore = AppStore.shared();
  @Local activeTab: string = 'all';
  @Local moments: Array<SharedMoment> = [];
  @Local newsList: Array<SharedNews> = [];
  @Local loading: boolean = false;
  @Local page: number = 1;
  @Local total: number = 0;

  @Monitor('store.momentVersion')
  onMomentChanged(): void {
    if (this.activeTab !== 'tourism') {
      this.loadMoments(true);
    }
  }

  aboutToAppear(): void {
    this.loadCurrentTab(true);
  }

  private loadCurrentTab(reset: boolean): void {
    if (this.activeTab === 'tourism') {
      this.loadNews();
    } else {
      this.loadMoments(reset);
    }
  }

  private async loadMoments(reset: boolean): Promise<void> {
    if (this.loading) {
      return;
    }
    this.loading = true;
    const targetPage = reset ? 1 : this.page + 1;
    const scope = this.activeTab === 'nearby' ? 'nearby' : 'all';
    try {
      const res = await ApiService.listMoments(scope, targetPage);
      this.total = res.total;
      this.page = targetPage;
      const items = res.items ? res.items : [];
      this.moments = reset ? items : this.moments.concat(items);
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private async loadNews(): Promise<void> {
    this.loading = true;
    try {
      const res = await ApiService.getTourismNews(1);
      this.newsList = res.items ? res.items : [];
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private openPublishMoment(): void {
    UiUtils.authorizeAndProceed(this.getUIContext(), 'dynamic', 0, async () => {
      this.store.pathStack.pushPathByName(RouteNames.PUBLISH_MOMENT, null);
    });
  }

  private async toggleLike(momentId: number, currentLiked: boolean): Promise<void> {
    try {
      if (currentLiked) {
        await ApiService.unlikeMoment(momentId);
      } else {
        await ApiService.likeMoment(momentId);
      }
      const next: Array<SharedMoment> = [];
      for (let i = 0; i < this.moments.length; i++) {
        const m = this.moments[i];
        if (m.id === momentId) {
          m.liked = !currentLiked;
          m.likeCount = Math.max(0, m.likeCount + (currentLiked ? -1 : 1));
        }
        next.push(m);
      }
      this.moments = next;
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private async sayHi(userId: number, nickname: string, avatar: string): Promise<void> {
    await UiUtils.authorizeAndProceed(this.getUIContext(), 'chat', userId, async () => {
      await ApiService.startConversation(userId);
      this.store.pathStack.pushPathByName(RouteNames.CHAT_ROOM, new ChatRouteParam(userId, nickname, avatar));
    });
  }

  private async handleMoreAction(momentId: number, authorUserId: number): Promise<void> {
    try {
      const res = await this.getUIContext().getPromptAction().showDialog({
        title: '更多操作',
        message: '请选择对该用户或动态的操作',
        buttons: [
          { text: '取消', color: AppColors.SUBTLE },
          { text: '举报', color: AppColors.PRIMARY },
          { text: '拉黑该用户', color: AppColors.DANGER }
        ]
      });
      if (res.index === 1) {
        this.store.pathStack.pushPathByName(
          RouteNames.REPORT,
          new ReportRouteParam(authorUserId, 'moment', momentId)
        );
      } else if (res.index === 2) {
        await ApiService.addBlacklist(authorUserId);
        UiUtils.toast(this.getUIContext(), '已加入小黑屋');
        this.loadMoments(true);
      }
    } catch (_err) {
      // Cancelled.
    }
  }

  build() {
    Column() {
      Row() {
        Row({ space: 18 }) {
          this.tabLabel('nearby', '附近')
          this.tabLabel('all', '全部')
          this.tabLabel('tourism', '旅游资讯')
        }
        Blank()
        Row({ space: 5 }) {
          AppIcon({ src: $r('app.media.ic_camera_plus'), iconSize: 13, tint: '#FFFFFF' })
          Text('发动态')
            .fontSize(13)
            .fontWeight(FontWeight.Medium)
            .fontColor('#FFFFFF')
        }
        .linearGradient({
          direction: GradientDirection.Right,
          colors: [[AppColors.PRIMARY, 0.0], [AppColors.PRIMARY_LIGHT, 1.0]]
        })
        .padding({ left: 12, right: 12, top: 6, bottom: 6 })
        .borderRadius(16)
        .onClick(() => {
          this.openPublishMoment();
        })
      }
      .width('100%')
      .height(54)
      .padding({ left: 16, right: 16 })
      .backgroundColor('#FFFFFF')
      .border({ width: { bottom: 1 }, color: AppColors.BORDER })

      if (this.activeTab === 'tourism') {
        if (this.newsList.length === 0 && !this.loading) {
          EmptyStateView({ title: '暂无旅游资讯', subtitle: '运营发布精彩攻略后将展示在这里' })
        } else {
          List({ space: 10 }) {
            ForEach(this.newsList, (n: SharedNews) => {
              ListItem() {
                Row({ space: 12 }) {
                  if (n.coverUrl.length > 0) {
                    Image(n.coverUrl)
                      .width(96)
                      .height(72)
                      .borderRadius(10)
                      .objectFit(ImageFit.Cover)
                  }
                  Column({ space: 6 }) {
                    Text(n.title)
                      .fontSize(15)
                      .fontWeight(FontWeight.Bold)
                      .fontColor(AppColors.INK)
                      .maxLines(2)
                    Text(FormatUtil.formatUnixDate(n.createdAt))
                      .fontSize(12)
                      .fontColor(AppColors.MUTED)
                  }
                  .layoutWeight(1)
                  .alignItems(HorizontalAlign.Start)
                }
                .width('100%')
                .padding(12)
                .backgroundColor('#FFFFFF')
                .borderRadius(14)
                .onClick(() => {
                  this.store.pathStack.pushPathByName(RouteNames.TOURISM_NEWS_DETAIL, new NavParamId(n.id));
                })
              }
            }, (n: SharedNews) => n.id.toString())
          }
          .padding(12)
          .layoutWeight(1)
          .width('100%')
        }
      } else {
        if (this.moments.length === 0 && !this.loading) {
          EmptyStateView({ title: '还没有动态', subtitle: '点击右上角“发动态”分享你的近况吧' })
        } else {
          Refresh({ refreshing: this.loading }) {
            List({ space: 10 }) {
              ForEach(this.moments, (m: SharedMoment) => {
                ListItem() {
                  MomentCard({
                    item: m,
                    onOpenAuthor: (uid: number) => {
                      this.store.pathStack.pushPathByName(RouteNames.USER_DETAIL, new NavParamId(uid));
                    },
                    onToggleLike: (id: number, liked: boolean) => {
                      this.toggleLike(id, liked);
                    },
                    onSayHi: (uid: number, nick: string, av: string) => {
                      this.sayHi(uid, nick, av);
                    },
                    onPlayVideo: (url: string) => {
                      this.store.pathStack.pushPathByName(RouteNames.VIDEO_PLAYER, new VideoPlayParam(0, url, '动态视频'));
                    },
                    onReportAuthor: (mid: number, uid: number) => {
                      this.handleMoreAction(mid, uid);
                    }
                  })
                }
              }, (m: SharedMoment) => `${m.id}-${m.liked}-${m.likeCount}`)
            }
            .padding(12)
            .width('100%')
            .height('100%')
            .onReachEnd(() => {
              if (!this.loading && this.moments.length < this.total) {
                this.loadMoments(false);
              }
            })
          }
          .onRefreshing(() => {
            this.loadMoments(true);
          })
          .layoutWeight(1)
          .width('100%')
        }
      }
    }
    .width('100%')
    .height('100%')
    .backgroundColor(AppColors.BG)
  }

  @Builder
  tabLabel(key: string, title: string) {
    Column({ space: 4 }) {
      Text(title)
        .fontSize(this.activeTab === key ? 19 : 16)
        .fontWeight(this.activeTab === key ? FontWeight.Bold : FontWeight.Medium)
        .fontColor(this.activeTab === key ? AppColors.INK : AppColors.SUBTLE)
      if (this.activeTab === key) {
        Divider().width(20).strokeWidth(3).color(AppColors.PRIMARY)
      }
    }
    .onClick(() => {
      if (this.activeTab !== key) {
        this.activeTab = key;
        this.loadCurrentTab(true);
      }
    })
  }
}
