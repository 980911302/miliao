import { AppConfig, AppColors } from '../../common/AppConfig';
import { StorageService } from '../../common/StorageService';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, LegalRouteParam } from '../../state/AppStore';

@ComponentV2
export struct LoginPage {
  private store: AppStore = AppStore.shared();
  @Local phone: string = '';
  @Local password: string = '';
  @Local agreed: boolean = StorageService.isTermsAgreed();
  @Local loading: boolean = false;
  @Local showConfigSheet: boolean = false;
  @Local serverUrlInput: string = StorageService.getBaseUrl();

  aboutToAppear(): void {
    if (this.store.sessionNotice.length > 0) {
      const msg = this.store.sessionNotice;
      this.store.sessionNotice = '';
      setTimeout(() => {
        UiUtils.alert(this.getUIContext(), '登录提示', msg);
      }, 150);
    }
  }

  private async submitLogin(): Promise<void> {
    if (!this.agreed) {
      UiUtils.toast(this.getUIContext(), '请先阅读并勾选《用户许可协议》和《隐私协议》');
      return;
    }
    if (this.phone.trim().length < 11) {
      UiUtils.toast(this.getUIContext(), '请输入 11 位手机号');
      return;
    }
    if (this.password.length < 5 || this.password.length > 20) {
      UiUtils.toast(this.getUIContext(), '密码长度需为 5-20 位');
      return;
    }
    this.loading = true;
    try {
      StorageService.setTermsAgreed(true);
      const res = await ApiService.login(this.phone.trim(), this.password, true);
      StorageService.setAuth(res.token, res.expiresAt, res.userId, res.onboardingStep);
      await this.store.enterAuthenticatedState(res.onboardingStep);
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private openLegalDoc(docType: string): void {
    this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam(docType));
  }

  build() {
    Stack({ alignContent: Alignment.Top }) {
      Row()
        .width('100%')
        .height(260)
        .linearGradient({
          angle: 180,
          colors: [['#FFE4EA', 0.0], [AppColors.BG, 1.0]]
        })

      Column() {
        Row() {
          Row({ space: 6 }) {
            Text('18+')
              .fontSize(11)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.PRIMARY)
            Text('实名成年人社交')
              .fontSize(11)
              .fontWeight(FontWeight.Medium)
              .fontColor(AppColors.SUBTLE)
          }
          .padding({ left: 10, right: 10, top: 5, bottom: 5 })
          .backgroundColor('#CCFFFFFF')
          .borderRadius(14)

          Blank()
          if (AppConfig.IS_DEBUG) {
            Text('服务地址')
              .fontSize(12)
              .fontColor(AppColors.SUBTLE)
              .padding({ left: 10, right: 10, top: 6, bottom: 6 })
              .backgroundColor('#FFFFFF')
              .borderRadius(14)
              .onClick(() => {
                this.serverUrlInput = StorageService.getBaseUrl();
                this.showConfigSheet = true;
              })
          }
        }
        .width('100%')
        .padding({ top: 38, bottom: 20 })

        Column({ space: 10 }) {
          Stack({ alignContent: Alignment.Center }) {
            Text('觅')
              .fontSize(28)
              .fontWeight(FontWeight.Bold)
              .fontColor('#FFFFFF')
          }
          .width(60)
          .height(60)
          .borderRadius(18)
          .linearGradient({
            angle: 135,
            colors: [[AppColors.PRIMARY, 0.0], [AppColors.PRIMARY_LIGHT, 1.0]]
          })
          .shadow({ radius: 18, color: '#38FF4D6D', offsetY: 6 })

          Text('欢迎来到觅聊')
            .fontSize(28)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.INK)
            .margin({ top: 4 })

          Text('同城真实社交 · 线下生活伴游邀约')
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
        }
        .width('100%')
        .alignItems(HorizontalAlign.Start)
        .padding({ bottom: 24 })

        Column({ space: 14 }) {
          Row({ space: 10 }) {
            Text('+86')
              .fontSize(14)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.INK)
              .padding({ right: 10 })
              .border({ width: { right: 1 }, color: AppColors.BORDER })

            TextInput({ placeholder: '请输入 11 位手机号', text: this.phone })
              .type(InputType.PhoneNumber)
              .maxLength(11)
              .height(48)
              .layoutWeight(1)
              .backgroundColor( Color.Transparent )
              .padding({ left: 0, right: 4 })
              .onChange((val: string) => {
                this.phone = val;
              })
          }
          .width('100%')
          .height(52)
          .padding({ left: 16, right: 12 })
          .backgroundColor(AppColors.BG)
          .borderRadius(14)

          TextInput({ placeholder: '请输入 5-20 位登录密码', text: this.password })
            .type(InputType.Password)
            .maxLength(20)
            .height(52)
            .backgroundColor(AppColors.BG)
            .borderRadius(14)
            .padding({ left: 16, right: 16 })
            .onChange((val: string) => {
              this.password = val;
            })

          Row({ space: 8 }) {
            Checkbox({ name: 'terms' })
              .select(this.agreed)
              .selectedColor(AppColors.PRIMARY)
              .onChange((checked: boolean) => {
                this.agreed = checked;
                StorageService.setTermsAgreed(checked);
              })

            Row() {
              Text('已阅读并同意')
                .fontSize(12)
                .fontColor(AppColors.SUBTLE)
              Text('《用户许可协议》')
                .fontSize(12)
                .fontWeight(FontWeight.Medium)
                .fontColor(AppColors.PRIMARY)
                .onClick(() => {
                  this.openLegalDoc('user_agreement');
                })
              Text('与')
                .fontSize(12)
                .fontColor(AppColors.SUBTLE)
              Text('《隐私政策》')
                .fontSize(12)
                .fontWeight(FontWeight.Medium)
                .fontColor(AppColors.PRIMARY)
                .onClick(() => {
                  this.openLegalDoc('privacy_policy');
                })
            }
            .layoutWeight(1)
          }
          .width('100%')
          .padding({ top: 2, bottom: 4 })

          Button(this.loading ? '正在安全登录...' : '立即登录')
            .width('100%')
            .height(50)
            .type(ButtonType.Capsule)
            .backgroundColor(AppColors.PRIMARY)
            .fontColor('#FFFFFF')
            .fontSize(16)
            .fontWeight(FontWeight.Bold)
            .shadow({ radius: 16, color: '#33FF4D6D', offsetY: 6 })
            .enabled(!this.loading)
            .onClick(() => {
              this.submitLogin();
            })

          Row() {
            Text('新用户手机号注册 ›')
              .fontSize(14)
              .fontColor(AppColors.PRIMARY)
              .fontWeight(FontWeight.Bold)
              .onClick(() => {
                this.store.pathStack.pushPathByName(RouteNames.REGISTER, null);
              })
            Blank()
            Text('忘记密码？')
              .fontSize(13)
              .fontColor(AppColors.SUBTLE)
              .onClick(() => {
                this.store.pathStack.pushPathByName(RouteNames.RESET_PASSWORD, null);
              })
          }
          .width('100%')
          .padding({ top: 6 })
        }
        .width('100%')
        .padding(20)
        .backgroundColor('#FFFFFF')
        .borderRadius(22)
        .shadow({ radius: 24, color: '#120F172A', offsetY: 8 })

        Blank()

        Column({ space: 4 }) {
          Text('三重真人活体与相册核验 · 守护真实同城交友')
            .fontSize(11)
            .fontColor(AppColors.SUBTLE)
          Text(this.store.bootstrap.icp.length > 0 ? `ICP备案：${this.store.bootstrap.icp}` : '未满 18 周岁未成年人严禁注册与使用')
            .fontSize(11)
            .fontColor(AppColors.MUTED)
        }
        .padding({ bottom: 18 })
      }
      .width('100%')
      .height('100%')
      .padding({ left: 22, right: 22 })
      .bindSheet($$this.showConfigSheet, this.serverConfigSheet(), { height: 280 })
    }
    .width('100%')
    .height('100%')
    .backgroundColor(AppColors.BG)
  }

  @Builder
  serverConfigSheet() {
    Column({ space: 14 }) {
      Text('后端服务地址配置')
        .fontSize(16)
        .fontWeight(FontWeight.Bold)
        .fontColor(AppColors.INK)
      Text(`当前契约版本：v${AppConfig.CLIENT_VERSION}`)
        .fontSize(12)
        .fontColor(AppColors.MUTED)
      TextInput({ placeholder: '例如 http://10.72.121.3:8000', text: this.serverUrlInput })
        .height(46)
        .backgroundColor('#F1F5F9')
        .borderRadius(10)
        .padding({ left: 12, right: 12 })
        .onChange((val: string) => {
          this.serverUrlInput = val;
        })
      Button('保存并刷新配置')
        .type(ButtonType.Capsule)
        .backgroundColor(AppColors.PRIMARY)
        .fontColor('#FFFFFF')
        .width('100%')
        .height(44)
        .onClick(async () => {
          StorageService.setBaseUrl(this.serverUrlInput);
          await this.store.loadBootstrap();
          this.showConfigSheet = false;
          UiUtils.toast(this.getUIContext(), '服务地址已更新');
        })
    }
    .width('100%')
    .padding(20)
  }
}
