import { SharedUsageRecord, SharedUserCard, UserVisitor } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { EmptyStateView, TopNavBar } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, NavParamId } from '../../state/AppStore';

@ComponentV2
export struct SocialListPage {
  @Param kind: string = 'following';
  private store: AppStore = AppStore.shared();
  @Local users: Array<SharedUserCard> = [];
  @Local visitors: Array<UserVisitor> = [];
  @Local visitorFullAccess: boolean = true;
  @Local visitorTotal: number = 0;
  @Local interactions: Array<SharedUsageRecord> = [];
  @Local loading: boolean = true;

  aboutToAppear(): void {
    this.loadData();
  }

  private getTitle(): string {
    switch (this.kind) {
      case 'fans':
        return '我的粉丝';
      case 'visitors':
        return '谁看过我（来访记录）';
      case 'interactions':
        return '会员互动足迹';
      default:
        return '我的关注';
    }
  }

  private async loadData(): Promise<void> {
    this.loading = true;
    try {
      if (this.kind === 'following') {
        const res = await ApiService.getFollowing(1);
        this.users = res.items ? res.items : [];
      } else if (this.kind === 'fans') {
        const res = await ApiService.getFans(1);
        this.users = res.items ? res.items : [];
      } else if (this.kind === 'visitors') {
        const res = await ApiService.getVisitors(1);
        this.visitorFullAccess = res.fullAccess;
        this.visitorTotal = res.total;
        this.visitors = res.items ? res.items : [];
      } else {
        const res = await ApiService.getInteractions(1);
        this.interactions = res.items ? res.items : [];
      }
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: this.getTitle(),
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        if (this.kind === 'visitors') {
          Column({ space: 10 }) {
            Row() {
              Text(`累计来访 ${this.visitorTotal} 人次`)
                .fontSize(14)
                .fontWeight(FontWeight.Bold)
                .fontColor(AppColors.INK)
              Blank()
              if (!this.visitorFullAccess) {
                Button('开通会员看完整明细')
                  .type(ButtonType.Capsule)
                  .height(32)
                  .fontSize(12)
                  .backgroundColor(AppColors.PRIMARY)
                  .fontColor('#FFFFFF')
                  .onClick(() => {
                    this.store.pathStack.pushPathByName(RouteNames.VIP_CENTER, null);
                  })
              }
            }
            .width('100%')
            .padding({ left: 16, right: 16, top: 12 })

            if (this.visitors.length === 0 && !this.loading) {
              EmptyStateView({ title: '暂无来访记录' })
            } else {
              List({ space: 8 }) {
                ForEach(this.visitors, (v: UserVisitor) => {
                  ListItem() {
                    Row({ space: 12 }) {
                      if (v.user.avatar.length > 0 && this.visitorFullAccess) {
                        Image(v.user.avatar).width(46).height(46).borderRadius(23).objectFit(ImageFit.Cover)
                      } else {
                        Column() {
                          Text(this.visitorFullAccess ? v.user.nickname.slice(0, 1) : '?').fontSize(18).fontColor(AppColors.PRIMARY)
                        }
                        .width(46)
                        .height(46)
                        .borderRadius(23)
                        .backgroundColor(AppColors.PRIMARY_SOFT)
                        .justifyContent(FlexAlign.Center)
                      }

                      Column({ space: 4 }) {
                        Text(v.user.nickname)
                          .fontSize(15)
                          .fontWeight(FontWeight.Medium)
                          .fontColor(AppColors.INK)
                        Text(`访问 ${v.visitCount} 次 · 最近 ${FormatUtil.formatUnixDateTime(v.lastVisitedAt)}${v.user.city.length > 0 ? ' · ' + v.user.city : ''}`)
                          .fontSize(12)
                          .fontColor(AppColors.SUBTLE)
                      }.layoutWeight(1).alignItems(HorizontalAlign.Start)

                      Text(this.visitorFullAccess ? '主页 ›' : '开通解锁 ›')
                        .fontSize(12)
                        .fontColor(AppColors.PRIMARY)
                    }
                    .width('100%')
                    .padding(12)
                    .backgroundColor('#FFFFFF')
                    .borderRadius(12)
                    .onClick(() => {
                      if (this.visitorFullAccess) {
                        this.store.pathStack.pushPathByName(RouteNames.USER_DETAIL, new NavParamId(v.user.userId));
                      } else {
                        this.store.pathStack.pushPathByName(RouteNames.VIP_CENTER, null);
                      }
                    })
                  }
                }, (v: UserVisitor, idx: number) => idx.toString() + '-' + v.user.userId.toString())
              }
              .padding(12)
              .layoutWeight(1)
              .width('100%')
            }
          }
          .layoutWeight(1)
          .width('100%')
        } else if (this.kind === 'interactions') {
          if (this.interactions.length === 0 && !this.loading) {
            EmptyStateView({ title: '暂无会员权益消耗足迹', subtitle: '解锁微信、发起聊天或看认证视频后会记录于此' })
          } else {
            List({ space: 8 }) {
              ForEach(this.interactions, (rec: SharedUsageRecord) => {
                ListItem() {
                  Row() {
                    Column({ space: 4 }) {
                      Text(`${FormatUtil.formatActionLabel(rec.action)} · 对方 ID:${rec.targetUserId}`)
                        .fontSize(15)
                        .fontWeight(FontWeight.Medium)
                        .fontColor(AppColors.INK)
                      Text(`${rec.usageDate}${rec.refunded ? ' · 客服已退回次数' : ''}`)
                        .fontSize(12)
                        .fontColor(rec.refunded ? AppColors.ONLINE : AppColors.MUTED)
                    }.layoutWeight(1).alignItems(HorizontalAlign.Start)

                    Text('去主页 ›').fontSize(12).fontColor(AppColors.PRIMARY)
                  }
                  .width('100%')
                  .padding(14)
                  .backgroundColor('#FFFFFF')
                  .borderRadius(12)
                  .onClick(() => {
                    this.store.pathStack.pushPathByName(RouteNames.USER_DETAIL, new NavParamId(rec.targetUserId));
                  })
                }
              }, (rec: SharedUsageRecord) => rec.id.toString())
            }
            .padding(12)
            .layoutWeight(1)
            .width('100%')
          }
        } else {
          if (this.users.length === 0 && !this.loading) {
            EmptyStateView({ title: this.kind === 'fans' ? '暂无粉丝' : '暂未关注任何人' })
          } else {
            List({ space: 8 }) {
              ForEach(this.users, (u: SharedUserCard) => {
                ListItem() {
                  Row({ space: 12 }) {
                    if (u.avatar.length > 0) {
                      Image(u.avatar).width(46).height(46).borderRadius(23).objectFit(ImageFit.Cover)
                    }
                    Column({ space: 4 }) {
                      Text(u.nickname).fontSize(15).fontWeight(FontWeight.Medium).fontColor(AppColors.INK)
                      Text(`${u.age}岁 · ${u.city}`).fontSize(12).fontColor(AppColors.SUBTLE)
                    }.layoutWeight(1).alignItems(HorizontalAlign.Start)

                    Text('主页 ›').fontSize(12).fontColor(AppColors.PRIMARY)
                  }
                  .width('100%')
                  .padding(12)
                  .backgroundColor('#FFFFFF')
                  .borderRadius(12)
                  .onClick(() => {
                    this.store.pathStack.pushPathByName(RouteNames.USER_DETAIL, new NavParamId(u.userId));
                  })
                }
              }, (u: SharedUserCard) => u.userId.toString())
            }
            .padding(12)
            .layoutWeight(1)
            .width('100%')
          }
        }
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
    }
    .hideTitleBar(true)
  }
}
