import { SharedNotification } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { EmptyStateView, TopNavBar } from '../../components/CommonWidgets';
import { UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct SystemNotificationsPage {
  private store: AppStore = AppStore.shared();
  @Local items: Array<SharedNotification> = [];
  @Local loading: boolean = true;

  aboutToAppear(): void {
    this.loadList();
  }

  private async loadList(): Promise<void> {
    this.loading = true;
    try {
      const res = await ApiService.getNotifications(1);
      this.items = res.items ? res.items : [];
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private async markRead(id: number): Promise<void> {
    try {
      await ApiService.markNotificationRead(id);
      const next: Array<SharedNotification> = [];
      for (let i = 0; i < this.items.length; i++) {
        const it = this.items[i];
        if (it.id === id) {
          it.read = true;
        }
        next.push(it);
      }
      this.items = next;
    } catch (_err) {
      // Ignore transient mark-read error.
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '消息助手 · 系统通知',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        if (!this.loading && this.items.length === 0) {
          EmptyStateView({ title: '暂无系统通知' })
        } else {
          List({ space: 8 }) {
            ForEach(this.items, (it: SharedNotification) => {
              ListItem() {
                Column({ space: 6 }) {
                  Row() {
                    Text(it.title)
                      .fontSize(15)
                      .fontWeight(it.read ? FontWeight.Normal : FontWeight.Bold)
                      .fontColor(AppColors.INK)
                      .layoutWeight(1)
                    if (!it.read) {
                      Text('未读')
                        .fontSize(10)
                        .fontColor('#FFFFFF')
                        .backgroundColor(AppColors.PRIMARY)
                        .padding({ left: 6, right: 6, top: 2, bottom: 2 })
                        .borderRadius(8)
                    }
                  }.width('100%')

                  Text(it.content)
                    .fontSize(13)
                    .fontColor(AppColors.SUBTLE)
                    .width('100%')
                  Text(FormatUtil.formatUnixDateTime(it.createdAt))
                    .fontSize(11)
                    .fontColor(AppColors.MUTED)
                    .width('100%')
                }
                .width('100%')
                .padding(14)
                .backgroundColor('#FFFFFF')
                .borderRadius(12)
                .onClick(() => {
                  if (!it.read) {
                    this.markRead(it.id);
                  }
                })
              }
            }, (it: SharedNotification) => `${it.id}-${it.read}`)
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
