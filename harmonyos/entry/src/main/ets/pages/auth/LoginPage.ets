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
    Stack({ alignContent: Alignment.Center }) {
      Column() {
        Column({ space: 10 }) {
          Row() {
            Text('觅聊')
              .fontSize(32)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.INK)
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

          Text('同城真实社交 · 线下生活旅游邀约（仅限年满 18 周岁成年人使用）')
            .fontSize(14)
            .fontColor(AppColors.SUBTLE)
            .width('100%')
        }
        .width('100%')
        .padding({ top: 56, bottom: 32 })

        Column({ space: 14 }) {
          TextInput({ placeholder: '请输入手机号', text: this.phone })
            .type(InputType.PhoneNumber)
            .maxLength(11)
            .height(50)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .padding({ left: 16, right: 16 })
            .onChange((val: string) => {
              this.phone = val;
            })

          TextInput({ placeholder: '请输入 5-20 位密码', text: this.password })
            .type(InputType.Password)
            .maxLength(20)
            .height(50)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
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
              Text('我已阅读并同意')
                .fontSize(12)
                .fontColor(AppColors.SUBTLE)
              Text('《用户许可协议》')
                .fontSize(12)
                .fontColor(AppColors.PRIMARY)
                .onClick(() => {
                  this.openLegalDoc('user_agreement');
                })
              Text('与')
                .fontSize(12)
                .fontColor(AppColors.SUBTLE)
              Text('《隐私协议》')
                .fontSize(12)
                .fontColor(AppColors.PRIMARY)
                .onClick(() => {
                  this.openLegalDoc('privacy_policy');
                })
            }
            .layoutWeight(1)
          }
          .width('100%')
          .padding({ top: 4, bottom: 8 })

          Button(this.loading ? '登录中...' : '立即登录')
            .width('100%')
            .height(50)
            .type(ButtonType.Capsule)
            .backgroundColor(AppColors.PRIMARY)
            .fontColor('#FFFFFF')
            .fontSize(16)
            .fontWeight(FontWeight.Bold)
            .enabled(!this.loading)
            .onClick(() => {
              this.submitLogin();
            })

          Row() {
            Text('新用户注册')
              .fontSize(14)
              .fontColor(AppColors.PRIMARY)
              .fontWeight(FontWeight.Medium)
              .onClick(() => {
                this.store.pathStack.pushPathByName(RouteNames.REGISTER, null);
              })
            Blank()
            Text('忘记密码？')
              .fontSize(14)
              .fontColor(AppColors.SUBTLE)
              .onClick(() => {
                this.store.pathStack.pushPathByName(RouteNames.RESET_PASSWORD, null);
              })
          }
          .width('100%')
          .padding({ top: 10 })
        }
        .width('100%')

        Blank()

        Text(this.store.bootstrap.icp.length > 0 ? `ICP备案：${this.store.bootstrap.icp}` : '觅聊同城实名社交 · 未满18周岁严禁注册')
          .fontSize(11)
          .fontColor(AppColors.MUTED)
          .padding({ bottom: 16 })
      }
      .width('100%')
      .height('100%')
      .padding({ left: 24, right: 24 })
      .backgroundColor(AppColors.BG)
      .bindSheet($$this.showConfigSheet, this.serverConfigSheet(), { height: 280 })
    }
    .width('100%')
    .height('100%')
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
