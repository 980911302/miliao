import { AppColors } from '../../common/AppConfig';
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
  private controller: TabsController = new TabsController();

  build() {
    Column() {
      Tabs({ barPosition: BarPosition.End, controller: this.controller, index: this.currentIndex }) {
        TabContent() {
          HomeTabView()
        }.tabBar(this.tabItem(0, '首页', '🏠', 0))

        TabContent() {
          MomentTabView()
        }.tabBar(this.tabItem(1, '发现', '✨', 0))

        TabContent() {
          InvitationTabView()
        }.tabBar(this.tabItem(2, '旅游', '✈️', 0))

        TabContent() {
          MessageTabView()
        }.tabBar(this.tabItem(3, '消息', '💬', this.store.unreadTotal + this.store.likeUnread))

        TabContent() {
          MineTabView()
        }.tabBar(this.tabItem(4, '我的', '👤', 0))
      }
      .scrollable(false)
      .barHeight(60)
      .barBackgroundColor('#FFFFFF')
      .onChange((index: number) => {
        this.currentIndex = index;
        if (index === 3) {
          this.store.refreshUnread();
        } else if (index === 4) {
          this.store.refreshMe();
          this.store.refreshVip();
        }
      })
    }
    .width('100%')
    .height('100%')
  }

  @Builder
  tabItem(idx: number, title: string, icon: string, badgeCount: number) {
    Column({ space: 2 }) {
      Stack({ alignContent: Alignment.TopEnd }) {
        Text(icon)
          .fontSize(20)
        if (badgeCount > 0) {
          Text(badgeCount > 99 ? '99+' : badgeCount.toString())
            .fontSize(9)
            .fontColor('#FFFFFF')
            .backgroundColor(AppColors.PRIMARY)
            .padding({ left: 4, right: 4, top: 1, bottom: 1 })
            .borderRadius(8)
            .translate({ x: 8, y: -4 })
        }
      }
      Text(title)
        .fontSize(11)
        .fontWeight(this.currentIndex === idx ? FontWeight.Bold : FontWeight.Normal)
        .fontColor(this.currentIndex === idx ? AppColors.PRIMARY : AppColors.SUBTLE)
    }
    .width('100%')
    .height('100%')
    .justifyContent(FlexAlign.Center)
  }
}
