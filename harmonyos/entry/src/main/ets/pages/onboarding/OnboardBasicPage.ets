import { LocationCity, UserOnboardBasicReq } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { StorageService } from '../../common/StorageService';
import { PickerHelper } from '../../core/native/MediaAndClipboardHelper';
import { MediaUploader } from '../../core/network/MediaUploader';
import { CityCache, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, RootStage } from '../../state/AppStore';

@ComponentV2
export struct OnboardBasicPage {
  private store: AppStore = AppStore.shared();
  @Local avatarKey: string = '';
  @Local avatarPreviewUrl: string = '';
  @Local nickname: string = '';
  @Local sex: string = 'male';
  @Local birthday: string = '1998-06-15';
  @Local province: string = '上海市';
  @Local city: string = '上海市';
  @Local cities: Array<LocationCity> = [];
  @Local showCitySheet: boolean = false;
  @Local uploading: boolean = false;
  @Local submitting: boolean = false;

  aboutToAppear(): void {
    CityCache.load().then((list) => {
      this.cities = list;
    });
  }

  private async pickAndUploadAvatar(): Promise<void> {
    const picked = await PickerHelper.pickImages(1);
    if (picked.length === 0) {
      return;
    }
    this.uploading = true;
    try {
      const done = await MediaUploader.uploadUri(picked[0], 'avatar');
      this.avatarKey = done.objectKey;
      this.avatarPreviewUrl = done.url;
      UiUtils.toast(this.getUIContext(), '头像上传成功');
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.uploading = false;
    }
  }

  private async submitStep1(): Promise<void> {
    if (this.avatarKey.length === 0) {
      UiUtils.toast(this.getUIContext(), '请先上传清晰正面头像');
      return;
    }
    const nick = this.nickname.trim();
    if (nick.length === 0 || nick.length > 6) {
      UiUtils.toast(this.getUIContext(), '昵称需为 1-6 字');
      return;
    }
    this.submitting = true;
    try {
      const req: UserOnboardBasicReq = {
        avatarKey: this.avatarKey,
        nickname: nick,
        sex: this.sex,
        birthday: this.birthday.trim(),
        province: this.province.trim(),
        city: this.city.trim()
      };
      await ApiService.onboardBasic(req);
      StorageService.setOnboardingStep(1);
      await this.store.refreshMe();
      this.store.stage = RootStage.ONBOARD_CHARM;
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.submitting = false;
    }
  }

  build() {
    Scroll() {
      Column({ space: 18 }) {
        Column({ space: 6 }) {
          Text('第 1 / 2 步 · 基础资料')
            .fontSize(22)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.INK)
          Text('请上传本人真实头像，性别提交后不可修改')
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
        }
        .width('100%')
        .alignItems(HorizontalAlign.Start)
        .padding({ top: 32 })

        Column({ space: 8 }) {
          Stack({ alignContent: Alignment.Center }) {
            if (this.avatarPreviewUrl.length > 0) {
              Image(this.avatarPreviewUrl)
                .width(96)
                .height(96)
                .borderRadius(48)
                .objectFit(ImageFit.Cover)
            } else {
              Column() {
                Text(this.uploading ? '上传中' : '+ 头像')
                  .fontSize(14)
                  .fontColor(AppColors.PRIMARY)
              }
              .width(96)
              .height(96)
              .borderRadius(48)
              .backgroundColor(AppColors.PRIMARY_SOFT)
              .justifyContent(FlexAlign.Center)
            }
          }
          .onClick(() => {
            if (!this.uploading) {
              this.pickAndUploadAvatar();
            }
          })

          Text('点击上传头像')
            .fontSize(12)
            .fontColor(AppColors.SUBTLE)
        }
        .width('100%')
        .alignItems(HorizontalAlign.Center)

        Column({ space: 12 }) {
          Text('昵称（最多 6 字）')
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
            .width('100%')
          TextInput({ placeholder: '请输入昵称', text: this.nickname })
            .maxLength(6)
            .height(48)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .padding({ left: 14, right: 14 })
            .onChange((val: string) => {
              this.nickname = val;
            })

          Text('性别（注册后不可修改）')
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
            .width('100%')
          Row({ space: 12 }) {
            Button('我是帅锅（男）')
              .type(ButtonType.Capsule)
              .height(44)
              .layoutWeight(1)
              .backgroundColor(this.sex === 'male' ? AppColors.PRIMARY : '#FFFFFF')
              .fontColor(this.sex === 'male' ? '#FFFFFF' : AppColors.INK)
              .onClick(() => {
                this.sex = 'male';
              })

            Button('我是女神（女）')
              .type(ButtonType.Capsule)
              .height(44)
              .layoutWeight(1)
              .backgroundColor(this.sex === 'female' ? AppColors.PRIMARY : '#FFFFFF')
              .fontColor(this.sex === 'female' ? '#FFFFFF' : AppColors.INK)
              .onClick(() => {
                this.sex = 'female';
              })
          }
          .width('100%')

          Text('生日（YYYY-MM-DD）')
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
            .width('100%')
          TextInput({ placeholder: '例如 1998-06-15', text: this.birthday })
            .height(48)
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .padding({ left: 14, right: 14 })
            .onChange((val: string) => {
              this.birthday = val;
            })

          Text('常驻城市')
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
            .width('100%')
          Row() {
            Text(this.city)
              .fontSize(15)
              .fontColor(AppColors.INK)
            Blank()
            Text('选择城市 ›')
              .fontSize(13)
              .fontColor(AppColors.PRIMARY)
          }
          .width('100%')
          .height(48)
          .backgroundColor('#FFFFFF')
          .borderRadius(12)
          .padding({ left: 14, right: 14 })
          .onClick(() => {
            this.showCitySheet = true;
          })
        }
        .width('100%')

        Button(this.submitting ? '保存中...' : '下一步：魅力加持')
          .type(ButtonType.Capsule)
          .backgroundColor(AppColors.PRIMARY)
          .fontColor('#FFFFFF')
          .width('100%')
          .height(50)
          .margin({ top: 10, bottom: 24 })
          .enabled(!this.submitting && !this.uploading)
          .onClick(() => {
            this.submitStep1();
          })
      }
      .width('100%')
      .padding({ left: 22, right: 22 })
    }
    .width('100%')
    .height('100%')
    .backgroundColor(AppColors.BG)
    .bindSheet($$this.showCitySheet, this.citySheetBuilder(), { height: 420 })
  }

  @Builder
  citySheetBuilder() {
    Column({ space: 10 }) {
      Text('选择常驻城市')
        .fontSize(16)
        .fontWeight(FontWeight.Bold)
        .fontColor(AppColors.INK)
        .padding({ top: 12 })

      List({ space: 6 }) {
        ForEach(this.cities, (c: LocationCity) => {
          ListItem() {
            Row() {
              Text(`${c.initial} · ${c.name}`)
                .fontSize(15)
                .fontColor(AppColors.INK)
              Blank()
              if (this.city === c.name) {
                Text('已选')
                  .fontSize(13)
                  .fontColor(AppColors.PRIMARY)
              }
            }
            .width('100%')
            .padding({ top: 12, bottom: 12, left: 8, right: 8 })
            .onClick(() => {
              this.city = c.name;
              this.province = c.name;
              this.showCitySheet = false;
            })
          }
        }, (c: LocationCity) => c.code + c.name)
      }
      .layoutWeight(1)
      .width('100%')
    }
    .width('100%')
    .padding(16)
  }
}
