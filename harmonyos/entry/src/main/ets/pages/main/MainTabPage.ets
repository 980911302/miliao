import { curves } from '@kit.ArkUI';
import { AppColors } from '../../common/AppConfig';
import { AppIcon } from '../../components/CommonWidgets';
import { AppStore } from '../../state/AppStore';
import { HomeTabView } from './HomeTabView';
import { InvitationTabView } from './InvitationTabView';
import { MessageTabView } from './MessageTabView';
import { MineTabView } from './MineTabView';
import { MomentTabView } from './MomentTabView';

@ComponentV2
export struct MainTabPage {
  private store: AppStore = AppStore.shared();
  @Local currentIndex: number = 0;
  @Local activeBounce: number = 1.0;
  private controller: TabsController = new TabsController();

  private selectTab(index: number): void {
    if (this.currentIndex === index) {
      return;
    }
    this.currentIndex = index;
    this.controller.changeIndex(index);
    this.activeBounce = 0.84;
    setTimeout(() => {
      try {
        this.getUIContext().animateTo({
          curve: curves.springMotion(0.3, 0.62)
        }, () => {
          this.activeBounce = 1.0;
        });
      } catch (_err) {
        this.activeBounce = 1.0;
      }
    }, 16);
    if (index === 3) {
      this.store.refreshUnread();
    } else if (index === 4) {
      this.store.refreshMe();
      this.store.refreshVip();
    }
  }

  build() {
    Column() {
      Tabs({ barPosition: BarPosition.End, controller: this.controller, index: this.currentIndex }) {
        TabContent() {
          HomeTabView()
        }.tabBar(this.tabItem(0, '首页', $r('app.media.ic_tab_home'), 0))

        TabContent() {
          MomentTabView()
        }.tabBar(this.tabItem(1, '发现', $r('app.media.ic_tab_moment'), 0))

        TabContent() {
          InvitationTabView()
        }.tabBar(this.tabItem(2, '邀约', $r('app.media.ic_tab_invite'), 0))

        TabContent() {
          MessageTabView()
        }.tabBar(this.tabItem(3, '消息', $r('app.media.ic_tab_chat'), this.store.unreadTotal + this.store.likeUnread))

        TabContent() {
          MineTabView()
        }.tabBar(this.tabItem(4, '我的', $r('app.media.ic_tab_mine'), 0))
      }
      .scrollable(false)
      .barHeight(66)
      .barBackgroundColor('#FAFFFFFF')
      .barBackgroundBlurStyle(BlurStyle.Thin)
      .onChange((index: number) => {
        this.currentIndex = index;
      })
    }
    .width('100%')
    .height('100%')
  }

  @Builder
  tabItem(idx: number, title: string, iconRes: Resource, badgeCount: number) {
    Column({ space: 3 }) {
      Stack({ alignContent: Alignment.TopEnd }) {
        Row() {
          AppIcon({
            src: iconRes,
            iconSize: 20,
            tint: this.currentIndex === idx ? AppColors.PRIMARY : AppColors.SUBTLE
          })
        }
        .width(this.currentIndex === idx ? 44 : 32)
        .height(28)
        .borderRadius(14)
        .justifyContent(FlexAlign.Center)
        .backgroundColor(this.currentIndex === idx ? '#1FFF4D6D' : '#00000000')
        .scale(this.currentIndex === idx ? { x: this.activeBounce, y: this.activeBounce } : { x: 1.0, y: 1.0 })

        if (badgeCount > 0) {
          Text(badgeCount > 99 ? '99+' : badgeCount.toString())
            .fontSize(9)
            .fontWeight(FontWeight.Bold)
            .fontColor('#FFFFFF')
            .backgroundColor(AppColors.PRIMARY)
            .border({ width: 1.5, color: '#FFFFFF' })
            .padding({ left: 5, right: 5, top: 1, bottom: 1 })
            .borderRadius(9)
            .translate({ x: 8, y: -4 })
        }
      }

      Text(title)
        .fontSize(11)
        .fontWeight(this.currentIndex === idx ? FontWeight.Bold : FontWeight.Medium)
        .fontColor(this.currentIndex === idx ? AppColors.PRIMARY : AppColors.SUBTLE)
    }
    .width('100%')
    .height('100%')
    .justifyContent(FlexAlign.Center)
    .onClick(() => {
      this.selectTab(idx);
    })
  }
}
