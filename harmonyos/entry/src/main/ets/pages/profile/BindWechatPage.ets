import { AppColors } from '../../common/AppConfig';
import { TopNavBar } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct BindWechatPage {
  private store: AppStore = AppStore.shared();
  @Local wechat: string = '';
  @Local saving: boolean = false;

  private async submitBind(): Promise<void> {
    const val = this.wechat.trim();
    if (val.length < 3) {
      UiUtils.toast(this.getUIContext(), '请输入有效的微信号');
      return;
    }
    this.saving = true;
    try {
      await ApiService.bindWechat(val);
      await this.store.refreshMe();
      UiUtils.toast(this.getUIContext(), '微信号绑定成功');
      this.store.pathStack.pop();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.saving = false;
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '微信号管理',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        Column({ space: 14 }) {
          if (this.store.me && this.store.me.sex === 'female' && !this.store.me.realPersonVerified) {
            Row() {
              Text('女神用户需先完成「真人认证」后才允许绑定微信号')
                .fontSize(13)
                .fontColor('#B45309')
                .layoutWeight(1)
              Text('去认证 ›')
                .fontSize(13)
                .fontColor(AppColors.PRIMARY)
                .onClick(() => {
                  this.store.pathStack.pushPathByName(RouteNames.VERIFY_CENTER, null);
                })
            }
            .width('100%')
            .padding(12)
            .backgroundColor('#FFFBEB')
            .borderRadius(10)
          }

          Text(`当前状态：${this.store.me && this.store.me.wechatMasked.length > 0 ? this.store.me.wechatMasked : '未绑定'}`)
            .fontSize(14)
            .fontColor(AppColors.SUBTLE)
            .width('100%')

          TextInput({ placeholder: '输入要绑定或修改的微信号', text: this.wechat })
            .height(48)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .padding({ left: 14, right: 14 })
            .onChange((v: string) => {
              this.wechat = v;
            })

          Button(this.saving ? '提交中...' : '保存微信号')
            .type(ButtonType.Capsule)
            .backgroundColor(AppColors.PRIMARY)
            .fontColor('#FFFFFF')
            .width('100%')
            .height(48)
            .enabled(!this.saving)
            .onClick(() => {
              this.submitBind();
            })
        }
        .padding(18)
        .width('100%')
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
    }
    .hideTitleBar(true)
  }
}
