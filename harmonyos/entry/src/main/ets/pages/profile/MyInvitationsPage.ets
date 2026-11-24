import { SharedInvitation } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { EmptyStateView, TopNavBar } from '../../components/CommonWidgets';
import { UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct MyInvitationsPage {
  private store: AppStore = AppStore.shared();
  @Local items: Array<SharedInvitation> = [];
  @Local loading: boolean = true;

  aboutToAppear(): void {
    this.loadMine();
  }

  private async loadMine(): Promise<void> {
    this.loading = true;
    try {
      const res = await ApiService.myInvitations(1);
      this.items = res.items ? res.items : [];
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private async removeInv(id: number): Promise<void> {
    const ok = await UiUtils.confirm(this.getUIContext(), '删除邀约', '确定撤回并删除该活动邀约？');
    if (!ok) {
      return;
    }
    try {
      await ApiService.deleteInvitation(id);
      this.store.invitationVersion++;
      await this.loadMine();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '我的旅游邀约',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        if (!this.loading && this.items.length === 0) {
          EmptyStateView({ title: '你还没有发布过邀约' })
        } else {
          List({ space: 10 }) {
            ForEach(this.items, (inv: SharedInvitation) => {
              ListItem() {
                Column({ space: 6 }) {
                  Row() {
                    Text(FormatUtil.formatSceneLabel(inv.scene))
                      .fontSize(12)
                      .fontColor('#FFFFFF')
                      .backgroundColor(AppColors.PRIMARY)
                      .padding({ left: 8, right: 8, top: 3, bottom: 3 })
                      .borderRadius(8)
                    Blank()
                    Text('删除')
                      .fontSize(13)
                      .fontColor(AppColors.DANGER)
                      .onClick(() => {
                        this.removeInv(inv.id);
                      })
                  }.width('100%')

                  Text(`${inv.originCity} → ${inv.destinationCity} · ${inv.poiName}`)
                    .fontSize(15)
                    .fontWeight(FontWeight.Bold)
                    .fontColor(AppColors.INK)
                    .width('100%')
                  Text(`${inv.startsOn} 至 ${inv.endsOn}`).fontSize(12).fontColor(AppColors.SUBTLE).width('100%')
                  Text(inv.plan).fontSize(13).fontColor(AppColors.INK).width('100%')
                }
                .width('100%')
                .padding(14)
                .backgroundColor('#FFFFFF')
                .borderRadius(12)
              }
            }, (inv: SharedInvitation) => inv.id.toString())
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
