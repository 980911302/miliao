import { SharedUserCard } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { EmptyStateView, TopNavBar } from '../../components/CommonWidgets';
import { UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct BlacklistPage {
  private store: AppStore = AppStore.shared();
  @Local items: Array<SharedUserCard> = [];
  @Local loading: boolean = true;

  aboutToAppear(): void {
    this.loadList();
  }

  private async loadList(): Promise<void> {
    this.loading = true;
    try {
      const res = await ApiService.getBlacklist(1);
      this.items = res.items ? res.items : [];
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private async removeFromBlacklist(userId: number): Promise<void> {
    try {
      await ApiService.removeBlacklist(userId);
      UiUtils.toast(this.getUIContext(), '已移出小黑屋，已恢复推荐可见与私聊');
      await this.loadList();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '小黑屋（黑名单）',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        if (!this.loading && this.items.length === 0) {
          EmptyStateView({ title: '小黑屋空空如也', subtitle: '被你拉黑的用户将在这里展示，可随时移出解除屏蔽' })
        } else {
          List({ space: 8 }) {
            ForEach(this.items, (u: SharedUserCard) => {
              ListItem() {
                Row({ space: 12 }) {
                  if (u.avatar.length > 0) {
                    Image(u.avatar).width(44).height(44).borderRadius(22).objectFit(ImageFit.Cover)
                  }
                  Column({ space: 3 }) {
                    Text(u.nickname).fontSize(15).fontWeight(FontWeight.Medium).fontColor(AppColors.INK)
                    Text(`ID:${u.userId} · ${u.city}`).fontSize(12).fontColor(AppColors.SUBTLE)
                  }.layoutWeight(1).alignItems(HorizontalAlign.Start)

                  Button('移出小黑屋')
                    .type(ButtonType.Capsule)
                    .height(32)
                    .fontSize(12)
                    .backgroundColor('#F1F5F9')
                    .fontColor(AppColors.INK)
                    .onClick(() => {
                      this.removeFromBlacklist(u.userId);
                    })
                }
                .width('100%')
                .padding(12)
                .backgroundColor('#FFFFFF')
                .borderRadius(12)
              }
            }, (u: SharedUserCard) => u.userId.toString())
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
