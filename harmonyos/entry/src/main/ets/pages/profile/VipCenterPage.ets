import { SharedOrder, SharedProduct, SharedTierConfig } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { AppIcon, TopNavBar } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { PayKitHelper } from '../../core/native/LivenessAndPayHelper';
import { ApiService } from '../../services/ApiService';
import { AppStore, LegalRouteParam } from '../../state/AppStore';

@ComponentV2
export struct VipCenterPage {
  private store: AppStore = AppStore.shared();
  @Local products: Array<SharedProduct> = [];
  @Local tiers: Array<SharedTierConfig> = [];
  @Local orders: Array<SharedOrder> = [];
  @Local selectedProductId: number = 0;
  @Local vipTermsAgreed: boolean = false;
  @Local paying: boolean = false;
  @Local showOrdersSheet: boolean = false;

  aboutToAppear(): void {
    this.loadData();
    this.restorePendingPurchases(true);
  }

  private async loadData(): Promise<void> {
    try {
      await this.store.loadBootstrap();
      const prodRes = await ApiService.getVipProducts();
      this.products = prodRes.products ? prodRes.products : [];
      this.tiers = prodRes.tiers ? prodRes.tiers : [];
      if (this.products.length > 0 && this.selectedProductId === 0) {
        this.selectedProductId = this.products[0].id;
      }
      await this.store.refreshVip();
      const ordRes = await ApiService.getOrders(1);
      this.orders = ordRes.items ? ordRes.items : [];
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private currentChannel(): string {
    if (this.store.bootstrap.switches.harmonyAliPay || this.store.bootstrap.payChannel === 'alipay') {
      return 'alipay';
    }
    return 'huawei_iap';
  }

  private selectedProduct(): SharedProduct | undefined {
    for (let i = 0; i < this.products.length; i++) {
      if (this.products[i].id === this.selectedProductId) {
        return this.products[i];
      }
    }
    return undefined;
  }

  private async restorePendingPurchases(silent: boolean): Promise<void> {
    try {
      const res = await PayKitHelper.restoreHuaweiPurchases();
      if (res.orders && res.orders.length > 0) {
        await this.store.refreshVip();
        await this.store.refreshMe();
        UiUtils.toast(this.getUIContext(), `已恢复 ${res.orders.length} 笔未发货订单`);
      } else if (!silent) {
        UiUtils.toast(this.getUIContext(), '暂无可恢复的掉单记录');
      }
    } catch (_err) {
      if (!silent) {
        UiUtils.toast(this.getUIContext(), '当前环境暂不支持查询华为 IAP 历史订单');
      }
    }
  }

  private async startPay(): Promise<void> {
    if (!this.vipTermsAgreed) {
      UiUtils.toast(this.getUIContext(), '请先阅读并勾选同意《觅聊 VIP / SVIP 会员服务协议》');
      return;
    }
    const prod = this.selectedProduct();
    if (!prod) {
      UiUtils.toast(this.getUIContext(), '请选择会员套餐');
      return;
    }
    const channel = this.currentChannel();
    this.paying = true;
    try {
      const created = await ApiService.createOrder(prod.id, channel);
      if (channel === 'alipay') {
        const opened = await PayKitHelper.openAlipayOrder(created.alipayOrderString);
        await UiUtils.alert(
          this.getUIContext(),
          '支付宝支付',
          opened
            ? `已创建订单 ${created.order.orderNo} 并拉起支付宝，完成付款后点击“刷新状态”查看会员生效情况。`
            : `订单 ${created.order.orderNo} 已创建（支付串已就绪）。若当前设备未安装支付宝，请在真机完成付款回调后刷新。`
        );
      } else {
        await PayKitHelper.payWithHuaweiIAP(created);
        UiUtils.toast(this.getUIContext(), '华为 IAP 支付成功，权益已生效');
      }
      await this.loadData();
      await this.store.refreshMe();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.paying = false;
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: 'VIP / SVIP 会员中心',
          rightText: '订单记录',
          onBack: () => {
            this.store.pathStack.pop();
          },
          onRightClick: () => {
            this.loadData();
            this.showOrdersSheet = true;
          }
        })

        Scroll() {
          Column({ space: 14 }) {
            // Tier Comparison Cards
            Text('普通 VIP 与 超级 SVIP 同时持有时每日次数叠加')
              .fontSize(12)
              .fontColor(AppColors.SUBTLE)
              .width('100%')

            Row({ space: 10 }) {
              ForEach(this.tiers, (t: SharedTierConfig) => {
                Column({ space: 7 }) {
                  Row({ space: 5 }) {
                    AppIcon({
                      src: t.tier === 'svip' ? $r('app.media.ic_crown') : $r('app.media.ic_gem'),
                      iconSize: 15,
                      tint: t.tier === 'svip' ? AppColors.SVIP_GOLD : AppColors.VIP_TEXT
                    })
                    Text(t.tier === 'svip' ? 'SVIP 超级尊享' : 'VIP 畅聊特权')
                      .fontSize(15)
                      .fontWeight(FontWeight.Bold)
                      .fontColor(t.tier === 'svip' ? AppColors.SVIP_GOLD : AppColors.VIP_TEXT)
                  }
                  Text(`每日解锁微信 ${t.wechatQuota} 次`)
                    .fontSize(12)
                    .fontColor(t.tier === 'svip' ? '#F8FAFC' : AppColors.INK)
                  Text(`每日私信搭讪 ${t.chatQuota} 人`)
                    .fontSize(12)
                    .fontColor(t.tier === 'svip' ? '#F8FAFC' : AppColors.INK)
                  Text(`每日认证视频 ${t.videoQuota} 条`)
                    .fontSize(12)
                    .fontColor(t.tier === 'svip' ? '#F8FAFC' : AppColors.INK)
                  Text(t.tier === 'svip' ? '含隐身访问 · 隐藏距离 · 隐藏足迹' : '含发动态 · 高级筛选 · 完整来访')
                    .fontSize(11)
                    .fontColor(t.tier === 'svip' ? '#D6D3D1' : AppColors.SUBTLE)
                }
                .layoutWeight(1)
                .padding(14)
                .alignItems(HorizontalAlign.Start)
                .backgroundColor(t.tier === 'svip' ? AppColors.SVIP_DARK : AppColors.VIP_BG)
                .border({ width: 1, color: t.tier === 'svip' ? '#66F6D365' : '#DDD6FE' })
                .borderRadius(16)
                .shadow({ radius: 12, color: '#140F172A', offsetY: 4 })
              }, (t: SharedTierConfig) => t.tier)
            }
            .width('100%')

            // Products List
            Text('选择开通套餐')
              .fontSize(15)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.INK)
              .width('100%')

            ForEach(this.products, (p: SharedProduct) => {
              Row() {
                Column({ space: 4 }) {
                  Row({ space: 6 }) {
                    Text(p.name)
                      .fontSize(15)
                      .fontWeight(FontWeight.Bold)
                      .fontColor(AppColors.INK)
                    Text(p.tier.toUpperCase())
                      .fontSize(10)
                      .fontColor('#FFFFFF')
                      .backgroundColor(p.tier === 'svip' ? AppColors.SVIP_TEXT : AppColors.VIP_TEXT)
                      .padding({ left: 6, right: 6, top: 2, bottom: 2 })
                      .borderRadius(6)
                    if (p.isPermanent) {
                      Text('永久')
                        .fontSize(10)
                        .fontColor('#FFFFFF')
                        .backgroundColor(AppColors.PRIMARY)
                        .padding({ left: 6, right: 6, top: 2, bottom: 2 })
                        .borderRadius(6)
                    }
                  }
                  Text(p.isPermanent ? '永久有效（不限次数累计销量独立）' : `有效期叠加 ${p.months} 个月`)
                    .fontSize(12)
                    .fontColor(AppColors.SUBTLE)
                }
                .layoutWeight(1)
                .alignItems(HorizontalAlign.Start)

                Text(FormatUtil.formatFenYuan(p.priceFen))
                  .fontSize(18)
                  .fontWeight(FontWeight.Bold)
                  .fontColor(AppColors.PRIMARY)
              }
              .width('100%')
              .padding(14)
              .backgroundColor('#FFFFFF')
              .borderRadius(14)
              .border({
                width: this.selectedProductId === p.id ? 2 : 1,
                color: this.selectedProductId === p.id ? AppColors.PRIMARY : AppColors.BORDER
              })
              .onClick(() => {
                this.selectedProductId = p.id;
              })
            }, (p: SharedProduct) => p.id.toString())

            // Active Channel & Restore
            Row() {
              Text(`当前支付通道：${this.currentChannel() === 'alipay' ? '支付宝 App 支付' : '华为应用内支付 (IAP)'}`)
                .fontSize(12)
                .fontColor(AppColors.SUBTLE)
              Blank()
              Text('恢复历史购买')
                .fontSize(12)
                .fontColor(AppColors.PRIMARY)
                .onClick(() => {
                  this.restorePendingPurchases(false);
                })
            }
            .width('100%')
            .padding({ top: 4 })

            Row({ space: 8 }) {
              Checkbox({ name: 'vip_terms' })
                .select(this.vipTermsAgreed)
                .selectedColor(AppColors.PRIMARY)
                .onChange((v: boolean) => {
                  this.vipTermsAgreed = v;
                })
              Row() {
                Text('我已阅读并同意')
                  .fontSize(12)
                  .fontColor(AppColors.SUBTLE)
                Text('《VIP / SVIP 会员服务协议》')
                  .fontSize(12)
                  .fontColor(AppColors.PRIMARY)
                  .onClick(() => {
                    this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam('vip_agreement'));
                  })
                Text('（单次购买·非自动续费）')
                  .fontSize(11)
                  .fontColor(AppColors.MUTED)
              }
              .layoutWeight(1)
            }
            .width('100%')

            Button(this.paying ? '支付处理中...' : '立即确认支付')
              .type(ButtonType.Capsule)
              .backgroundColor(AppColors.PRIMARY)
              .fontColor('#FFFFFF')
              .width('100%')
              .height(50)
              .fontSize(16)
              .fontWeight(FontWeight.Bold)
              .enabled(!this.paying)
              .onClick(() => {
                this.startPay();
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
      .bindSheet($$this.showOrdersSheet, this.ordersSheet(), { height: 440 })
    }
    .hideTitleBar(true)
  }

  @Builder
  ordersSheet() {
    Column({ space: 10 }) {
      Text('我的充值订单')
        .fontSize(16)
        .fontWeight(FontWeight.Bold)
        .padding({ top: 10 })
      List({ space: 8 }) {
        ForEach(this.orders, (o: SharedOrder) => {
          ListItem() {
            Row() {
              Column({ space: 3 }) {
                Text(`${o.tier.toUpperCase()} ${o.isPermanent ? '永久' : o.months + '个月'} · ${FormatUtil.formatOrderStatus(o.status)}`)
                  .fontSize(14)
                  .fontWeight(FontWeight.Medium)
                  .fontColor(AppColors.INK)
                Text(`订单号：${o.orderNo} · ${o.channel}`)
                  .fontSize(11)
                  .fontColor(AppColors.MUTED)
              }.layoutWeight(1).alignItems(HorizontalAlign.Start)

              Text(FormatUtil.formatFenYuan(o.priceFen))
                .fontSize(14)
                .fontWeight(FontWeight.Bold)
                .fontColor(AppColors.PRIMARY)
            }
            .width('100%')
            .padding(10)
            .backgroundColor('#F8FAFC')
            .borderRadius(10)
          }
        }, (o: SharedOrder) => o.orderNo)
      }.layoutWeight(1).width('100%')
    }.padding(16).width('100%')
  }
}
