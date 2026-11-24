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
  @Local showBirthdaySheet: boolean = false;
  @Local uploading: boolean = false;
  @Local submitting: boolean = false;

  private maxAdultDate(): Date {
    const now = new Date();
    return new Date(now.getFullYear() - 18, now.getMonth(), now.getDate());
  }

  private isAdultBirthday(dateStr: string): boolean {
    const parts = dateStr.trim().split('-');
    if (parts.length !== 3) {
      return false;
    }
    const y = Number(parts[0]);
    const m = Number(parts[1]);
    const d = Number(parts[2]);
    if (Number.isNaN(y) || Number.isNaN(m) || Number.isNaN(d) || y < 1930) {
      return false;
    }
    const now = new Date();
    let age = now.getFullYear() - y;
    const curMonth = now.getMonth() + 1;
    const curDay = now.getDate();
    if (curMonth < m || (curMonth === m && curDay < d)) {
      age--;
    }
    return age >= 18;
  }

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
    if (!this.isAdultBirthday(this.birthday)) {
      UiUtils.toast(this.getUIContext(), '未满 18 周岁不可注册使用觅聊');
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
      Column({ space: 16 }) {
        Column({ space: 8 }) {
          Row({ space: 8 }) {
            Row().height(5).layoutWeight(1).borderRadius(3).backgroundColor(AppColors.PRIMARY)
            Row().height(5).layoutWeight(1).borderRadius(3).backgroundColor('#E2E8F0')
          }
          .width('100%')
          .padding({ bottom: 4 })

          Text('第 1 / 2 步 · 完善基础资料')
            .fontSize(23)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.INK)
          Text('上传本人清晰正面头像，性别保存后不可更改')
            .fontSize(13)
            .fontColor(AppColors.SUBTLE)
        }
        .width('100%')
        .alignItems(HorizontalAlign.Start)
        .padding({ top: 28 })

        Column({ space: 8 }) {
          Stack({ alignContent: Alignment.BottomEnd }) {
            if (this.avatarPreviewUrl.length > 0) {
              Image(this.avatarPreviewUrl)
                .width(100)
                .height(100)
                .borderRadius(50)
                .objectFit(ImageFit.Cover)
                .border({ width: 3, color: '#FFFFFF' })
                .shadow({ radius: 14, color: '#22FF4D6D', offsetY: 4 })
            } else {
              Column({ space: 4 }) {
                Text('+')
                  .fontSize(26)
                  .fontWeight(FontWeight.Bold)
                  .fontColor(AppColors.PRIMARY)
                Text(this.uploading ? '上传中' : '上传头像')
                  .fontSize(12)
                  .fontWeight(FontWeight.Medium)
                  .fontColor(AppColors.PRIMARY)
              }
              .width(100)
              .height(100)
              .borderRadius(50)
              .backgroundColor(AppColors.PRIMARY_SOFT)
              .border({ width: 2, color: '#FFD6DF' })
              .justifyContent(FlexAlign.Center)
            }
          }
          .onClick(() => {
            if (!this.uploading) {
              this.pickAndUploadAvatar();
            }
          })

          Text('真实本人头像更容易通过真人认证与获得搭讪')
            .fontSize(11)
            .fontColor(AppColors.MUTED)
        }
        .width('100%')
        .alignItems(HorizontalAlign.Center)
        .padding({ top: 4, bottom: 4 })

        Column({ space: 14 }) {
          Column({ space: 6 }) {
            Text('你的昵称（1-6 字）')
              .fontSize(12)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.SUBTLE)
              .width('100%')
            TextInput({ placeholder: '取一个好听的称呼吧', text: this.nickname })
              .maxLength(6)
              .height(48)
              .backgroundColor(AppColors.BG)
              .borderRadius(12)
              .padding({ left: 14, right: 14 })
              .onChange((val: string) => {
                this.nickname = val;
              })
          }
          .width('100%')

          Column({ space: 6 }) {
            Text('你的性别（提交后不可修改）')
              .fontSize(12)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.SUBTLE)
              .width('100%')
            Row({ space: 12 }) {
              Button('♂ 我是男生')
                .type(ButtonType.Capsule)
                .height(44)
                .layoutWeight(1)
                .fontWeight(FontWeight.Bold)
                .backgroundColor(this.sex === 'male' ? AppColors.INK : AppColors.BG)
                .fontColor(this.sex === 'male' ? '#FFFFFF' : AppColors.INK)
                .onClick(() => {
                  this.sex = 'male';
                })

              Button('♀ 我是女生')
                .type(ButtonType.Capsule)
                .height(44)
                .layoutWeight(1)
                .fontWeight(FontWeight.Bold)
                .backgroundColor(this.sex === 'female' ? AppColors.PRIMARY : AppColors.BG)
                .fontColor(this.sex === 'female' ? '#FFFFFF' : AppColors.INK)
                .onClick(() => {
                  this.sex = 'female';
                })
            }
            .width('100%')
          }
          .width('100%')

          Column({ space: 6 }) {
            Text('出生日期（须年满 18 周岁）')
              .fontSize(12)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.SUBTLE)
              .width('100%')
            Row() {
              Text(this.birthday)
                .fontSize(15)
                .fontWeight(FontWeight.Medium)
                .fontColor(AppColors.INK)
              Blank()
              Text('选择日期 ›')
                .fontSize(13)
                .fontWeight(FontWeight.Medium)
                .fontColor(AppColors.PRIMARY)
            }
            .width('100%')
            .height(48)
            .backgroundColor(AppColors.BG)
            .borderRadius(12)
            .padding({ left: 14, right: 14 })
            .onClick(() => {
              this.showBirthdaySheet = true;
            })
          }
          .width('100%')

          Column({ space: 6 }) {
            Text('常驻城市')
              .fontSize(12)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.SUBTLE)
              .width('100%')
            Row() {
              Text(this.city)
                .fontSize(15)
                .fontWeight(FontWeight.Medium)
                .fontColor(AppColors.INK)
              Blank()
              Text('切换城市 ›')
                .fontSize(13)
                .fontWeight(FontWeight.Medium)
                .fontColor(AppColors.PRIMARY)
            }
            .width('100%')
            .height(48)
            .backgroundColor(AppColors.BG)
            .borderRadius(12)
            .padding({ left: 14, right: 14 })
            .onClick(() => {
              this.showCitySheet = true;
            })
          }
          .width('100%')
        }
        .width('100%')
        .padding(18)
        .backgroundColor('#FFFFFF')
        .borderRadius(22)
        .shadow({ radius: 22, color: '#120F172A', offsetY: 8 })

        Button(this.submitting ? '保存资料中...' : '下一步：选择魅力标签')
          .type(ButtonType.Capsule)
          .backgroundColor(AppColors.PRIMARY)
          .fontColor('#FFFFFF')
          .fontSize(16)
          .fontWeight(FontWeight.Bold)
          .width('100%')
          .height(50)
          .shadow({ radius: 16, color: '#33FF4D6D', offsetY: 6 })
          .margin({ top: 6, bottom: 24 })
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
    .bindSheet($$this.showBirthdaySheet, this.birthdaySheetBuilder(), { height: 340 })
  }

  @Builder
  birthdaySheetBuilder() {
    Column({ space: 12 }) {
      Text('选择出生日期（仅限年满 18 周岁）')
        .fontSize(16)
        .fontWeight(FontWeight.Bold)
        .fontColor(AppColors.INK)
        .padding({ top: 12 })

      DatePicker({
        start: new Date('1955-01-01'),
        end: this.maxAdultDate(),
        selected: new Date(this.birthday)
      })
        .onDateChange((val: Date) => {
          const y = val.getFullYear();
          const m = (val.getMonth() + 1).toString().padStart(2, '0');
          const d = val.getDate().toString().padStart(2, '0');
          this.birthday = `${y}-${m}-${d}`;
        })
        .layoutWeight(1)

      Button('确认日期')
        .type(ButtonType.Capsule)
        .backgroundColor(AppColors.PRIMARY)
        .fontColor('#FFFFFF')
        .width('100%')
        .height(44)
        .onClick(() => {
          this.showBirthdaySheet = false;
        })
    }
    .width('100%')
    .padding(16)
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
