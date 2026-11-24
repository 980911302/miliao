import { UserOnboardCharmReq } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { StorageService } from '../../common/StorageService';
import { UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, RootStage } from '../../state/AppStore';

@ComponentV2
export struct OnboardCharmPage {
  private store: AppStore = AppStore.shared();
  @Local selectedTags: Array<string> = [];
  @Local signature: string = '';
  @Local submitting: boolean = false;

  private toggleTag(tag: string): void {
    const idx = this.selectedTags.indexOf(tag);
    if (idx >= 0) {
      const next: Array<string> = [];
      for (let i = 0; i < this.selectedTags.length; i++) {
        if (i !== idx) {
          next.push(this.selectedTags[i]);
        }
      }
      this.selectedTags = next;
      return;
    }
    if (this.selectedTags.length >= 10) {
      UiUtils.toast(this.getUIContext(), '最多选择 10 个自我画像标签');
      return;
    }
    const next: Array<string> = this.selectedTags.slice();
    next.push(tag);
    this.selectedTags = next;
  }

  private async submitStep2(): Promise<void> {
    this.submitting = true;
    try {
      const req: UserOnboardCharmReq = {
        portraitTags: this.selectedTags,
        signature: this.signature.trim()
      };
      await ApiService.onboardCharm(req);
      StorageService.setOnboardingStep(2);
      await this.store.enterAuthenticatedState(2);
      this.store.stage = RootStage.MAIN;
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.submitting = false;
    }
  }

  build() {
    Scroll() {
      Column({ space: 16 }) {
        Column({ space: 8 }) {
          Row({ space: 8 }) {
            Row().height(5).layoutWeight(1).borderRadius(3).backgroundColor(AppColors.PRIMARY)
            Row().height(5).layoutWeight(1).borderRadius(3).backgroundColor(AppColors.PRIMARY)
          }
          .width('100%')
          .padding({ bottom: 4 })

          Text('第 2 / 2 步 · 魅力画像加持')
            .fontSize(23)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.INK)
          Text(`挑选代表你生活态度的标签（已选 ${this.selectedTags.length}/10 个）`)
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
        }
        .width('100%')
        .alignItems(HorizontalAlign.Start)
        .padding({ top: 28 })

        Column({ space: 14 }) {
          Flex({ wrap: FlexWrap.Wrap }) {
            ForEach(this.store.bootstrap.portraitTags, (tag: string) => {
              Text(tag)
                .fontSize(13)
                .fontWeight(this.selectedTags.indexOf(tag) >= 0 ? FontWeight.Bold : FontWeight.Medium)
                .fontColor(this.selectedTags.indexOf(tag) >= 0 ? '#FFFFFF' : AppColors.INK)
                .backgroundColor(this.selectedTags.indexOf(tag) >= 0 ? AppColors.PRIMARY : AppColors.BG)
                .padding({ left: 14, right: 14, top: 8, bottom: 8 })
                .borderRadius(18)
                .margin({ right: 8, bottom: 10 })
                .onClick(() => {
                  this.toggleTag(tag);
                })
            }, (tag: string) => tag)
          }
          .width('100%')

          Column({ space: 8 }) {
            Row() {
              Text('个性签名')
                .fontSize(12)
                .fontWeight(FontWeight.Bold)
                .fontColor(AppColors.SUBTLE)
              Blank()
              Text(`${this.signature.length}/120`)
                .fontSize(11)
                .fontColor(AppColors.MUTED)
            }
            .width('100%')

            TextArea({ placeholder: '写一句关于周末爱好、看展或旅行偏好的介绍，更容易收到心动回应...', text: this.signature })
              .height(106)
              .maxLength(120)
              .backgroundColor(AppColors.BG)
              .borderRadius(14)
              .padding(12)
              .onChange((val: string) => {
                this.signature = val;
              })
          }
          .width('100%')
        }
        .width('100%')
        .padding(18)
        .backgroundColor('#FFFFFF')
        .borderRadius(22)
        .shadow({ radius: 22, color: '#120F172A', offsetY: 8 })

        Button(this.submitting ? '正在开启同城推荐...' : '完成并进入觅聊')
          .type(ButtonType.Capsule)
          .backgroundColor(AppColors.PRIMARY)
          .fontColor('#FFFFFF')
          .fontSize(16)
          .fontWeight(FontWeight.Bold)
          .width('100%')
          .height(50)
          .shadow({ radius: 16, color: '#33FF4D6D', offsetY: 6 })
          .margin({ top: 8 })
          .enabled(!this.submitting)
          .onClick(() => {
            this.submitStep2();
          })
      }
      .width('100%')
      .padding({ left: 22, right: 22, bottom: 32 })
    }
    .width('100%')
    .height('100%')
    .backgroundColor(AppColors.BG)
  }
}
