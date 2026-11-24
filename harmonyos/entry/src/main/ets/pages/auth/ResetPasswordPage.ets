import { AppColors } from '../../common/AppConfig';
import { TopNavBar } from '../../components/CommonWidgets';
import { UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct ResetPasswordPage {
  private store: AppStore = AppStore.shared();
  @Local phone: string = '';
  @Local code: string = '';
  @Local password: string = '';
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
    if (this.phone.trim().length < 11) {
      UiUtils.toast(this.getUIContext(), '请输入正确的手机号');
      return;
    }
    try {
      const res = await ApiService.sendSms(this.phone.trim(), 'reset');
      this.countdown = res.retryAfter > 0 ? res.retryAfter : 60;
      UiUtils.toast(this.getUIContext(), '重置验证码已发送');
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

  private async submitReset(): Promise<void> {
    if (this.phone.trim().length < 11 || this.code.trim().length !== 4) {
      UiUtils.toast(this.getUIContext(), '请输入手机号与 4 位验证码');
      return;
    }
    if (this.password.length < 5 || this.password.length > 20) {
      UiUtils.toast(this.getUIContext(), '新密码需为 5-20 位');
      return;
    }
    this.loading = true;
    try {
      await ApiService.resetPassword(this.phone.trim(), this.password, this.code.trim());
      UiUtils.toast(this.getUIContext(), '密码已重置，请重新登录');
      this.store.pathStack.pop();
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
          title: '短信找回密码',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        Column({ space: 14 }) {
          TextInput({ placeholder: '注册手机号', text: this.phone })
            .type(InputType.PhoneNumber)
            .maxLength(11)
            .height(48)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .padding({ left: 14, right: 14 })
            .onChange((v: string) => {
              this.phone = v;
            })

          Row({ space: 10 }) {
            TextInput({ placeholder: '4 位验证码', text: this.code })
              .type(InputType.Number)
              .maxLength(4)
              .height(48)
              .backgroundColor('#FFFFFF')
              .borderRadius(12)
              .padding({ left: 14, right: 14 })
              .layoutWeight(1)
              .onChange((v: string) => {
                this.code = v;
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

          TextInput({ placeholder: '设置新密码（5-20位）', text: this.password })
            .type(InputType.Password)
            .maxLength(20)
            .height(48)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .padding({ left: 14, right: 14 })
            .onChange((v: string) => {
              this.password = v;
            })

          Button(this.loading ? '提交中...' : '重置密码')
            .type(ButtonType.Capsule)
            .backgroundColor(AppColors.PRIMARY)
            .fontColor('#FFFFFF')
            .width('100%')
            .height(48)
            .enabled(!this.loading)
            .onClick(() => {
              this.submitReset();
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
