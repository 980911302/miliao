import { SharedMoment } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { EmptyStateView, TopNavBar } from '../../components/CommonWidgets';
import { MomentCard } from '../../components/MomentCard';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, VideoPlayParam } from '../../state/AppStore';

@ComponentV2
export struct MyMomentsPage {
  private store: AppStore = AppStore.shared();
  @Local items: Array<SharedMoment> = [];
  @Local loading: boolean = true;

  aboutToAppear(): void {
    this.loadMine();
  }

  private async loadMine(): Promise<void> {
    this.loading = true;
    try {
      const res = await ApiService.myMoments(1);
      this.items = res.items ? res.items : [];
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private async removeMoment(id: number): Promise<void> {
    const ok = await UiUtils.confirm(this.getUIContext(), '删除动态', '确定删除这条动态？');
    if (!ok) {
      return;
    }
    try {
      await ApiService.deleteMoment(id);
      this.store.momentVersion++;
      await this.loadMine();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '我的动态',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        if (!this.loading && this.items.length === 0) {
          EmptyStateView({ title: '你还没有发布过动态' })
        } else {
          List({ space: 10 }) {
            ForEach(this.items, (m: SharedMoment) => {
              ListItem() {
                MomentCard({
                  item: m,
                  showDelete: true,
                  onPlayVideo: (url: string) => {
                    this.store.pathStack.pushPathByName(RouteNames.VIDEO_PLAYER, new VideoPlayParam(0, url));
                  },
                  onDeleteMoment: (id: number) => {
                    this.removeMoment(id);
                  }
                })
              }
            }, (m: SharedMoment) => `${m.id}-${m.likeCount}`)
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
