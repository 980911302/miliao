import { LocationCity, SharedUserCard } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { StorageService } from '../../common/StorageService';
import { AppIcon, EmptyStateView } from '../../components/CommonWidgets';
import { CityCache, RouteNames, UiUtils } from '../../components/UiUtils';
import { UserCardItem } from '../../components/UserCardItem';
import { ApiService } from '../../services/ApiService';
import { AppStore, NavParamId } from '../../state/AppStore';

@ComponentV2
export struct HomeTabView {
  private store: AppStore = AppStore.shared();
  @Local activeTab: string = 'recommended';
  @Local users: Array<SharedUserCard> = [];
  @Local page: number = 1;
  @Local total: number = 0;
  @Local loading: boolean = false;
  @Local filterSex: string = StorageService.getFilterPref().sex;
  @Local filterCity: string = StorageService.getFilterPref().city;
  @Local showFilterSheet: boolean = false;
  @Local cities: Array<LocationCity> = [];

  aboutToAppear(): void {
    this.loadUsers(true);
    CityCache.load().then((list) => {
      this.cities = list;
    });
  }

  private async loadUsers(reset: boolean): Promise<void> {
    if (this.loading) {
      return;
    }
    this.loading = true;
    const targetPage = reset ? 1 : this.page + 1;
    try {
      const res = await ApiService.discoveryUsers(
        this.activeTab,
        targetPage,
        20,
        this.activeTab === 'nearby' ? '' : this.filterSex,
        this.activeTab === 'nearby' ? '' : this.filterCity
      );
      this.total = res.total;
      this.page = targetPage;
      const incoming = res.items ? res.items : [];
      this.users = reset ? incoming : this.users.concat(incoming);
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private openAdvancedFilter(): void {
    UiUtils.authorizeAndProceed(this.getUIContext(), 'filter', 0, async () => {
      this.showFilterSheet = true;
    });
  }

  build() {
    Column() {
      // Top Tabs & Advanced Filter
      Row() {
        Row({ space: 18 }) {
          this.tabLabel('nearby', '同城')
          this.tabLabel('recommended', '推荐')
          this.tabLabel('new', '新人')
        }
        Blank()
        if (this.activeTab !== 'nearby') {
          Row({ space: 5 }) {
            AppIcon({ src: $r('app.media.ic_sliders'), iconSize: 13, tint: AppColors.PRIMARY })
            Text(this.filterCity.length > 0 || this.filterSex.length > 0 ? '已筛选' : '高级筛选')
              .fontSize(13)
              .fontWeight(FontWeight.Medium)
              .fontColor(AppColors.PRIMARY)
          }
          .backgroundColor(AppColors.PRIMARY_SOFT)
          .padding({ left: 12, right: 12, top: 6, bottom: 6 })
          .borderRadius(16)
          .onClick(() => {
            this.openAdvancedFilter();
          })
        } else if (this.store.currentCity.length > 0) {
          Row({ space: 4 }) {
            AppIcon({ src: $r('app.media.ic_pin'), iconSize: 13, tint: AppColors.PRIMARY })
            Text(this.store.currentCity)
              .fontSize(12)
              .fontColor(AppColors.SUBTLE)
          }
        }
      }
      .width('100%')
      .height(54)
      .padding({ left: 16, right: 16 })
      .backgroundColor('#FFFFFF')
      .border({ width: { bottom: 1 }, color: AppColors.BORDER })

      if (this.loading && this.users.length === 0) {
        Column() {
          LoadingProgress().width(32).height(32).color(AppColors.PRIMARY)
        }
        .layoutWeight(1)
        .width('100%')
        .justifyContent(FlexAlign.Center)
      } else if (this.users.length === 0) {
        Scroll() {
          EmptyStateView({
            title: '暂无符合条件的用户',
            subtitle: '尝试切换榜单或重置筛选条件再看看'
          })
        }
        .layoutWeight(1)
        .width('100%')
      } else {
        Refresh({ refreshing: this.loading }) {
          Grid() {
            ForEach(this.users, (card: SharedUserCard) => {
              GridItem() {
                UserCardItem({
                  user: card,
                  onSelect: (userId: number) => {
                    this.store.pathStack.pushPathByName(RouteNames.USER_DETAIL, new NavParamId(userId));
                  }
                })
              }
            }, (card: SharedUserCard) => card.userId.toString())
          }
          .columnsTemplate('1fr 1fr')
          .columnsGap(10)
          .rowsGap(10)
          .cachedCount(6)
          .padding(12)
          .width('100%')
          .height('100%')
          .onReachEnd(() => {
            if (!this.loading && this.users.length < this.total) {
              this.loadUsers(false);
            }
          })
        }
        .onRefreshing(() => {
          this.loadUsers(true);
        })
        .layoutWeight(1)
        .width('100%')
      }
    }
    .width('100%')
    .height('100%')
    .backgroundColor(AppColors.BG)
    .bindSheet($$this.showFilterSheet, this.filterSheetBuilder(), { height: 480 })
  }

  @Builder
  tabLabel(key: string, title: string) {
    Column({ space: 5 }) {
      Text(title)
        .fontSize(this.activeTab === key ? 20 : 16)
        .fontWeight(this.activeTab === key ? FontWeight.Bold : FontWeight.Medium)
        .fontColor(this.activeTab === key ? AppColors.INK : AppColors.MUTED)
      Row()
        .width(this.activeTab === key ? 22 : 0)
        .height(4)
        .borderRadius(2)
        .linearGradient({
          direction: GradientDirection.Right,
          colors: [[AppColors.PRIMARY, 0.0], [AppColors.PRIMARY_LIGHT, 1.0]]
        })
    }
    .onClick(() => {
      if (this.activeTab !== key) {
        try {
          this.getUIContext().animateTo({ duration: 220, curve: Curve.FastOutSlowIn }, () => {
            this.activeTab = key;
          });
        } catch (_err) {
          this.activeTab = key;
        }
        this.loadUsers(true);
      }
    })
  }

  @Builder
  filterSheetBuilder() {
    Column({ space: 14 }) {
      Row() {
        Text('高级筛选')
          .fontSize(17)
          .fontWeight(FontWeight.Bold)
          .fontColor(AppColors.INK)
        Blank()
        Text('清除条件')
          .fontSize(13)
          .fontColor(AppColors.SUBTLE)
          .onClick(() => {
            this.filterSex = '';
            this.filterCity = '';
            StorageService.setFilterPref('', '');
            this.showFilterSheet = false;
            this.loadUsers(true);
          })
      }
      .width('100%')

      Text('筛选性别')
        .fontSize(13)
        .fontColor(AppColors.SUBTLE)
        .width('100%')
      Row({ space: 10 }) {
        this.sexChip('', '默认异性')
        this.sexChip('female', '仅看女神')
        this.sexChip('male', '仅看帅锅')
      }
      .width('100%')

      Text('指定城市')
        .fontSize(13)
        .fontColor(AppColors.SUBTLE)
        .width('100%')
      List({ space: 4 }) {
        ListItem() {
          Text(this.filterCity.length === 0 ? '✓ 全国不限' : '全国不限')
            .fontSize(14)
            .fontColor(this.filterCity.length === 0 ? AppColors.PRIMARY : AppColors.INK)
            .padding({ top: 10, bottom: 10 })
            .onClick(() => {
              this.filterCity = '';
            })
        }
        ForEach(this.cities, (c: LocationCity) => {
          ListItem() {
            Text(this.filterCity === c.name ? `✓ ${c.initial} · ${c.name}` : `${c.initial} · ${c.name}`)
              .fontSize(14)
              .fontColor(this.filterCity === c.name ? AppColors.PRIMARY : AppColors.INK)
              .padding({ top: 10, bottom: 10 })
              .onClick(() => {
                this.filterCity = c.name;
              })
          }
        }, (c: LocationCity) => c.code + c.name)
      }
      .layoutWeight(1)
      .width('100%')

      Button('应用筛选')
        .type(ButtonType.Capsule)
        .backgroundColor(AppColors.PRIMARY)
        .fontColor('#FFFFFF')
        .width('100%')
        .height(44)
        .onClick(() => {
          StorageService.setFilterPref(this.filterSex, this.filterCity);
          this.showFilterSheet = false;
          this.loadUsers(true);
        })
    }
    .width('100%')
    .padding(18)
  }

  @Builder
  sexChip(val: string, label: string) {
    Text(label)
      .fontSize(13)
      .fontColor(this.filterSex === val ? '#FFFFFF' : AppColors.INK)
      .backgroundColor(this.filterSex === val ? AppColors.PRIMARY : '#F1F5F9')
      .padding({ left: 14, right: 14, top: 8, bottom: 8 })
      .borderRadius(16)
      .onClick(() => {
        this.filterSex = val;
      })
  }
}
