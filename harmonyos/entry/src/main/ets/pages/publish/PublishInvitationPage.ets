import { InvitationCreateReq, LocationCity, LocationPOI } from '../../api/Models';
import { AppConfig, AppColors, SceneOption } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { TopNavBar } from '../../components/CommonWidgets';
import { CityCache, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct PublishInvitationPage {
  private store: AppStore = AppStore.shared();
  @Local scene: string = 'travel';
  @Local originCity: string = this.store.currentCity.length > 0 ? this.store.currentCity : '上海市';
  @Local destinationCity: string = '杭州市';
  @Local startsOn: string = FormatUtil.formatUnixDate(Math.floor(Date.now() / 1000) + 86400);
  @Local endsOn: string = FormatUtil.formatUnixDate(Math.floor(Date.now() / 1000) + 86400 * 3);
  @Local plan: string = '';
  @Local poiKeyword: string = '';
  @Local selectedPoi: LocationPOI = { address: '人民广场附近', city: '上海市', latitude: 31.23, longitude: 121.47, name: '市中心约定点' };
  @Local pois: Array<LocationPOI> = [];
  @Local cities: Array<LocationCity> = [];
  @Local pickingTarget: string = '';
  @Local showCitySheet: boolean = false;
  @Local showPoiSheet: boolean = false;
  @Local submitting: boolean = false;

  aboutToAppear(): void {
    CityCache.load().then((list) => {
      this.cities = list;
    });
  }

  private async searchPois(): Promise<void> {
    try {
      const res = await ApiService.searchPois(this.poiKeyword.trim(), this.destinationCity, 1);
      this.pois = res.items ? res.items : [];
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private swapCities(): void {
    const tmp = this.originCity;
    this.originCity = this.destinationCity;
    this.destinationCity = tmp;
  }

  private async submit(): Promise<void> {
    if (this.plan.trim().length < 2) {
      UiUtils.toast(this.getUIContext(), '请填写活动计划描述');
      return;
    }
    if (Date.parse(this.endsOn) < Date.parse(this.startsOn)) {
      UiUtils.toast(this.getUIContext(), '结束日期不得早于开始日期');
      return;
    }
    this.submitting = true;
    try {
      const req: InvitationCreateReq = {
        scene: this.scene,
        originCity: this.originCity,
        destinationCity: this.destinationCity,
        startsOn: this.startsOn.trim(),
        endsOn: this.endsOn.trim(),
        plan: this.plan.trim(),
        poiName: this.selectedPoi.name,
        latitude: this.selectedPoi.latitude,
        longitude: this.selectedPoi.longitude
      };
      await ApiService.createInvitation(req);
      this.store.invitationVersion++;
      UiUtils.toast(this.getUIContext(), '邀约发布成功');
      this.store.pathStack.pop();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.submitting = false;
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '发布线下邀约',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        Scroll() {
          Column({ space: 14 }) {
            Text('选择活动场景').fontSize(13).fontColor(AppColors.SUBTLE).width('100%')
            Flex({ wrap: FlexWrap.Wrap }) {
              ForEach(AppConfig.SCENES, (sc: SceneOption) => {
                Row({ space: 6 }) {
                  Circle({ width: 6, height: 6 })
                    .fill(this.scene === sc.key ? '#FFFFFF' : sc.accent)
                  Text(sc.label)
                    .fontSize(13)
                    .fontWeight(FontWeight.Medium)
                    .fontColor(this.scene === sc.key ? '#FFFFFF' : AppColors.INK)
                }
                .backgroundColor(this.scene === sc.key ? AppColors.PRIMARY : '#FFFFFF')
                .padding({ left: 13, right: 14, top: 8, bottom: 8 })
                .borderRadius(16)
                .margin({ right: 8, bottom: 8 })
                .onClick(() => {
                  this.scene = sc.key;
                })
              }, (sc: SceneOption) => sc.key)
            }

            // Origin & Destination with Swap
            Row({ space: 10 }) {
              Column({ space: 4 }) {
                Text('出发城市').fontSize(11).fontColor(AppColors.MUTED)
                Text(this.originCity).fontSize(16).fontWeight(FontWeight.Bold).fontColor(AppColors.INK)
              }
              .layoutWeight(1)
              .padding(12)
              .backgroundColor('#FFFFFF')
              .borderRadius(12)
              .onClick(() => {
                this.pickingTarget = 'origin';
                this.showCitySheet = true;
              })

              Button('⇄')
                .type(ButtonType.Circle)
                .backgroundColor(AppColors.PRIMARY_SOFT)
                .fontColor(AppColors.PRIMARY)
                .onClick(() => {
                  this.swapCities();
                })

              Column({ space: 4 }) {
                Text('目的城市').fontSize(11).fontColor(AppColors.MUTED)
                Text(this.destinationCity).fontSize(16).fontWeight(FontWeight.Bold).fontColor(AppColors.INK)
              }
              .layoutWeight(1)
              .padding(12)
              .backgroundColor('#FFFFFF')
              .borderRadius(12)
              .onClick(() => {
                this.pickingTarget = 'dest';
                this.showCitySheet = true;
              })
            }
            .width('100%')

            // Dates & Summary
            Column({ space: 8 }) {
              Row({ space: 10 }) {
                Column({ space: 4 }) {
                  Text('开始日期').fontSize(12).fontColor(AppColors.SUBTLE).width('100%')
                  TextInput({ text: this.startsOn })
                    .height(42)
                    .backgroundColor('#F1F5F9')
                    .borderRadius(8)
                    .onChange((v: string) => {
                      this.startsOn = v;
                    })
                }.layoutWeight(1)

                Column({ space: 4 }) {
                  Text('结束日期').fontSize(12).fontColor(AppColors.SUBTLE).width('100%')
                  TextInput({ text: this.endsOn })
                    .height(42)
                    .backgroundColor('#F1F5F9')
                    .borderRadius(8)
                    .onChange((v: string) => {
                      this.endsOn = v;
                    })
                }.layoutWeight(1)
              }
              Text(FormatUtil.calcTripSummary(this.startsOn, this.endsOn))
                .fontSize(12)
                .fontColor(AppColors.PRIMARY)
                .width('100%')
            }
            .width('100%')
            .padding(14)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)

            // POI Picker
            Row() {
              Column({ space: 4 }) {
                Text('约定地点（高德/POI 搜索）').fontSize(12).fontColor(AppColors.MUTED)
                Text(`${this.selectedPoi.name} · ${this.selectedPoi.address}`)
                  .fontSize(14)
                  .fontColor(AppColors.INK)
                  .maxLines(1)
              }
              .layoutWeight(1)
              .alignItems(HorizontalAlign.Start)
              Text('搜索 ›').fontSize(13).fontColor(AppColors.PRIMARY)
            }
            .width('100%')
            .padding(14)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .onClick(() => {
              this.searchPois();
              this.showPoiSheet = true;
            })

            TextArea({ placeholder: '描述你的行程安排、时间偏好与期待同行的人...', text: this.plan })
              .height(120)
              .backgroundColor('#FFFFFF')
              .borderRadius(12)
              .padding(12)
              .onChange((v: string) => {
                this.plan = v;
              })

            Button(this.submitting ? '提交中...' : '确认发布邀约')
              .type(ButtonType.Capsule)
              .backgroundColor(AppColors.PRIMARY)
              .fontColor('#FFFFFF')
              .width('100%')
              .height(48)
              .enabled(!this.submitting)
              .onClick(() => {
                this.submit();
              })
          }
          .padding(16)
        }
        .layoutWeight(1)
        .width('100%')
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
      .bindSheet($$this.showCitySheet, this.citySheet(), { height: 420 })
      .bindSheet($$this.showPoiSheet, this.poiSheet(), { height: 440 })
    }
    .hideTitleBar(true)
  }

  @Builder
  citySheet() {
    Column({ space: 10 }) {
      Text(this.pickingTarget === 'origin' ? '选择出发城市' : '选择目的城市')
        .fontSize(16)
        .fontWeight(FontWeight.Bold)
        .padding({ top: 10 })
      List({ space: 4 }) {
        ForEach(this.cities, (c: LocationCity) => {
          ListItem() {
            Text(`${c.initial} · ${c.name}`)
              .fontSize(15)
              .padding({ top: 10, bottom: 10 })
              .width('100%')
              .onClick(() => {
                if (this.pickingTarget === 'origin') {
                  this.originCity = c.name;
                } else {
                  this.destinationCity = c.name;
                }
                this.showCitySheet = false;
              })
          }
        }, (c: LocationCity) => c.code + c.name)
      }.layoutWeight(1).width('100%')
    }.padding(16).width('100%')
  }

  @Builder
  poiSheet() {
    Column({ space: 10 }) {
      Text('周边地点 / 关键词搜索').fontSize(16).fontWeight(FontWeight.Bold).padding({ top: 8 })
      Row({ space: 8 }) {
        TextInput({ placeholder: '输入景点/商圈/影院名称', text: this.poiKeyword })
          .height(40)
          .backgroundColor('#F1F5F9')
          .borderRadius(8)
          .layoutWeight(1)
          .onChange((v: string) => {
            this.poiKeyword = v;
          })
        Button('搜索')
          .height(40)
          .backgroundColor(AppColors.PRIMARY)
          .fontColor('#FFFFFF')
          .onClick(() => {
            this.searchPois();
          })
      }.width('100%')

      List({ space: 6 }) {
        ForEach(this.pois, (poi: LocationPOI) => {
          ListItem() {
            Column({ space: 3 }) {
              Text(poi.name).fontSize(14).fontWeight(FontWeight.Medium).fontColor(AppColors.INK)
              Text(`${poi.city} · ${poi.address}`).fontSize(12).fontColor(AppColors.SUBTLE)
            }
            .width('100%')
            .alignItems(HorizontalAlign.Start)
            .padding({ top: 10, bottom: 10 })
            .onClick(() => {
              this.selectedPoi = poi;
              this.showPoiSheet = false;
            })
          }
        }, (poi: LocationPOI, idx: number) => idx.toString() + poi.name)
      }.layoutWeight(1).width('100%')
    }.padding(16).width('100%')
  }
}
