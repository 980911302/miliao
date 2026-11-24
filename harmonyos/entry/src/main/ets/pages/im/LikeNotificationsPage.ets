import { MomentLikeNotification } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { EmptyStateView, TopNavBar } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, NavParamId } from '../../state/AppStore';

@ComponentV2
export struct LikeNotificationsPage {
  private store: AppStore = AppStore.shared();
  @Local items: Array<MomentLikeNotification> = [];
  @Local loading: boolean = true;

  aboutToAppear(): void {
    this.loadList();
  }

  private async loadList(): Promise<void> {
    this.loading = true;
    try {
      const res = await ApiService.getLikeNotifications(1);
      this.items = res.items ? res.items : [];
      this.store.likeUnread = 0;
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
          title: '点赞提醒',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        if (!this.loading && this.items.length === 0) {
          EmptyStateView({ title: '暂未收到新的点赞' })
        } else {
          List({ space: 8 }) {
            ForEach(this.items, (it: MomentLikeNotification) => {
              ListItem() {
                Row({ space: 12 }) {
                  if (it.user.avatar.length > 0) {
                    Image(it.user.avatar).width(44).height(44).borderRadius(22).objectFit(ImageFit.Cover)
                  }
                  Column({ space: 4 }) {
                    Text(`${it.user.nickname} 赞了你的动态`)
                      .fontSize(15)
                      .fontWeight(FontWeight.Medium)
                      .fontColor(AppColors.INK)
                    Text(`${FormatUtil.formatUnixDateTime(it.createdAt)} · 动态 #${it.momentId}`)
                      .fontSize(12)
                      .fontColor(AppColors.MUTED)
                  }
                  .layoutWeight(1)
                  .alignItems(HorizontalAlign.Start)

                  Text('看主页 ›').fontSize(12).fontColor(AppColors.PRIMARY)
                }
                .width('100%')
                .padding(14)
                .backgroundColor('#FFFFFF')
                .borderRadius(12)
                .onClick(() => {
                  this.store.pathStack.pushPathByName(RouteNames.USER_DETAIL, new NavParamId(it.user.userId));
                })
              }
            }, (it: MomentLikeNotification) => it.id.toString())
          }
          .padding(12)
          .layoutWeight(1)
          .width('100%')
        }
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
    }
    .hideTitleBar(true)
  }
}
