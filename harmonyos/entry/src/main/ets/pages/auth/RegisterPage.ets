import { AppColors } from '../../common/AppConfig';
import { StorageService } from '../../common/StorageService';
import { TopNavBar } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, LegalRouteParam } from '../../state/AppStore';

@ComponentV2
export struct RegisterPage {
  private store: AppStore = AppStore.shared();
  @Local phone: string = '';
  @Local code: string = '';
  @Local password: string = '';
  @Local agreed: boolean = StorageService.isTermsAgreed();
  @Local countdown: number = 0;
  @Local loading: boolean = false;
  private timerId: number = -1;

  aboutToDisappear(): void {
    if (this.timerId >= 0) {
      clearInterval(this.timerId);
      this.timerId = -1;
    }
  }

  private async sendSms(): Promise<void> {
    if (!this.agreed) {
      UiUtils.toast(this.getUIContext(), '请先阅读并勾选《用户许可协议》与《隐私协议》');
      return;
    }
    if (this.phone.trim().length < 11) {
      UiUtils.toast(this.getUIContext(), '请输入正确的 11 位手机号');
      return;
    }
    try {
      const res = await ApiService.sendSms(this.phone.trim(), 'register');
      this.countdown = res.retryAfter > 0 ? res.retryAfter : 60;
      UiUtils.toast(this.getUIContext(), '短信验证码已发送');
      if (this.timerId >= 0) {
        clearInterval(this.timerId);
      }
      this.timerId = setInterval(() => {
        if (this.countdown <= 1) {
          this.countdown = 0;
          clearInterval(this.timerId);
          this.timerId = -1;
        } else {
          this.countdown--;
        }
      }, 1000);
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private async submitRegister(): Promise<void> {
    if (!this.agreed) {
      UiUtils.toast(this.getUIContext(), '请先同意《用户许可协议》与《隐私协议》');
      return;
    }
    if (this.phone.trim().length < 11 || this.code.trim().length !== 4) {
      UiUtils.toast(this.getUIContext(), '请输入手机号及 4 位验证码');
      return;
    }
    if (this.password.length < 5 || this.password.length > 20) {
      UiUtils.toast(this.getUIContext(), '密码长度需为 5-20 位');
      return;
    }
    this.loading = true;
    try {
      StorageService.setTermsAgreed(true);
      const res = await ApiService.register(this.phone.trim(), this.password, this.code.trim(), true);
      StorageService.setAuth(res.token, res.expiresAt, res.userId, res.onboardingStep);
      this.store.pathStack.clear();
      await this.store.enterAuthenticatedState(res.onboardingStep);
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '手机号注册',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        Column({ space: 14 }) {
          Text('注册觅聊账号，开启同城真实相遇（仅限年满 18 周岁成年人注册）')
            .fontSize(14)
            .fontColor(AppColors.SUBTLE)
            .width('100%')
            .padding({ top: 10, bottom: 6 })

          TextInput({ placeholder: '请输入手机号', text: this.phone })
            .type(InputType.PhoneNumber)
            .maxLength(11)
            .height(48)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .padding({ left: 14, right: 14 })
            .onChange((val: string) => {
              this.phone = val;
            })

          Row({ space: 10 }) {
            TextInput({ placeholder: '4 位短信验证码', text: this.code })
              .type(InputType.Number)
              .maxLength(4)
              .height(48)
              .backgroundColor('#FFFFFF')
              .borderRadius(12)
              .padding({ left: 14, right: 14 })
              .layoutWeight(1)
              .onChange((val: string) => {
                this.code = val;
              })

            Button(this.countdown > 0 ? `${this.countdown}s` : '获取验证码')
              .height(48)
              .borderRadius(12)
              .backgroundColor(this.countdown > 0 ? '#CBD5E1' : AppColors.PRIMARY)
              .fontColor('#FFFFFF')
              .enabled(this.countdown === 0)
              .onClick(() => {
                this.sendSms();
              })
          }
          .width('100%')

          TextInput({ placeholder: '设置密码（5-20位）', text: this.password })
            .type(InputType.Password)
            .maxLength(20)
            .height(48)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .padding({ left: 14, right: 14 })
            .onChange((val: string) => {
              this.password = val;
            })

          Row({ space: 8 }) {
            Checkbox({ name: 'reg_terms' })
              .select(this.agreed)
              .selectedColor(AppColors.PRIMARY)
              .onChange((v: boolean) => {
                this.agreed = v;
              })
            Row() {
              Text('我已阅读并同意')
                .fontSize(12)
                .fontColor(AppColors.SUBTLE)
              Text('《用户许可协议》')
                .fontSize(12)
                .fontColor(AppColors.PRIMARY)
                .onClick(() => {
                  this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam('user_agreement'));
                })
              Text('与')
                .fontSize(12)
                .fontColor(AppColors.SUBTLE)
              Text('《隐私协议》')
                .fontSize(12)
                .fontColor(AppColors.PRIMARY)
                .onClick(() => {
                  this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam('privacy_policy'));
                })
            }
            .layoutWeight(1)
          }
          .width('100%')

          Button(this.loading ? '提交中...' : '完成注册并完善资料')
            .type(ButtonType.Capsule)
            .backgroundColor(AppColors.PRIMARY)
            .fontColor('#FFFFFF')
            .width('100%')
            .height(48)
            .enabled(!this.loading)
            .onClick(() => {
              this.submitRegister();
            })
        }
        .width('100%')
        .padding(20)
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
    }
    .hideTitleBar(true)
  }
}
