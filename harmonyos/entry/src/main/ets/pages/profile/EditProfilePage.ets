import { LocationCity, UserUpdateProfileReq } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { TopNavBar } from '../../components/CommonWidgets';
import { CityCache, UiUtils } from '../../components/UiUtils';
import { PickerHelper } from '../../core/native/MediaAndClipboardHelper';
import { MediaUploader } from '../../core/network/MediaUploader';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct EditProfilePage {
  private store: AppStore = AppStore.shared();
  @Local avatarKey: string = '';
  @Local avatarUrl: string = '';
  @Local nickname: string = '';
  @Local birthday: string = '';
  @Local heightCm: string = '';
  @Local province: string = '';
  @Local city: string = '';
  @Local occupation: string = '';
  @Local relationship: string = '';
  @Local signature: string = '';
  @Local tags: Array<string> = [];
  @Local cities: Array<LocationCity> = [];
  @Local showCitySheet: boolean = false;
  @Local showOccSheet: boolean = false;
  @Local saving: boolean = false;
  private originalAvatarUrl: string = '';

  aboutToAppear(): void {
    const me = this.store.me;
    if (me) {
      this.avatarUrl = me.avatar;
      this.originalAvatarUrl = me.avatar;
      this.nickname = me.nickname;
      this.birthday = me.birthday;
      this.heightCm = me.heightCm > 0 ? me.heightCm.toString() : '';
      this.province = me.province;
      this.city = me.city;
      this.occupation = me.occupation;
      this.relationship = me.relationship;
      this.signature = me.signature;
      this.tags = me.portraitTags ? me.portraitTags.slice() : [];
    }
    CityCache.load().then((list) => {
      this.cities = list;
    });
  }

  private async pickAvatar(): Promise<void> {
    if (this.store.me && this.store.me.realPersonVerified) {
      const ok = await UiUtils.confirm(
        this.getUIContext(),
        '更换头像提醒',
        '您已通过真人认证，更换与原头像不一致的新头像后，系统将自动撤销真人认证与相册认证并清空照片人脸匹配标记，确定更换？',
        '继续更换'
      );
      if (!ok) {
        return;
      }
    }
    const uris = await PickerHelper.pickImages(1);
    if (uris.length === 0) {
      return;
    }
    try {
      const res = await MediaUploader.uploadUri(uris[0], 'avatar');
      this.avatarKey = res.objectKey;
      this.avatarUrl = res.url;
      UiUtils.toast(this.getUIContext(), '新头像已上传，点击保存后生效');
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private extractKeyFromUrlOrKeep(): string {
    if (this.avatarKey.length > 0) {
      return this.avatarKey;
    }
    // Extract object key if presigned URL points to users/... path; otherwise keep empty and prompt re-upload if needed.
    const idx = this.originalAvatarUrl.indexOf('/users/');
    if (idx >= 0) {
      const rest = this.originalAvatarUrl.slice(idx + 1);
      const q = rest.indexOf('?');
      return q >= 0 ? rest.slice(0, q) : rest;
    }
    return '';
  }

  private toggleTag(tag: string): void {
    const idx = this.tags.indexOf(tag);
    if (idx >= 0) {
      const next: Array<string> = [];
      for (let i = 0; i < this.tags.length; i++) {
        if (i !== idx) {
          next.push(this.tags[i]);
        }
      }
      this.tags = next;
    } else if (this.tags.length < 10) {
      const next = this.tags.slice();
      next.push(tag);
      this.tags = next;
    }
  }

  private async saveProfile(): Promise<void> {
    const nick = this.nickname.trim();
    if (nick.length === 0 || nick.length > 6) {
      UiUtils.toast(this.getUIContext(), '昵称需为 1-6 字');
      return;
    }
    this.saving = true;
    try {
      const req: UserUpdateProfileReq = {
        avatarKey: this.extractKeyFromUrlOrKeep(),
        birthday: this.birthday.trim(),
        city: this.city.trim(),
        province: this.province.trim().length > 0 ? this.province.trim() : this.city.trim(),
        nickname: nick,
        heightCm: Number(this.heightCm) > 0 ? Number(this.heightCm) : 0,
        occupation: this.occupation.trim(),
        relationship: this.relationship.trim(),
        signature: this.signature.trim(),
        portraitTags: this.tags
      };
      await ApiService.updateProfile(req);
      await this.store.refreshMe();
      UiUtils.toast(this.getUIContext(), '个人资料已更新');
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
          title: '编辑个人资料',
          rightText: this.saving ? '保存中' : '保存',
          onBack: () => {
            this.store.pathStack.pop();
          },
          onRightClick: () => {
            if (!this.saving) {
              this.saveProfile();
            }
          }
        })

        Scroll() {
          Column({ space: 14 }) {
            Column({ space: 8 }) {
              Image(this.avatarUrl)
                .width(84)
                .height(84)
                .borderRadius(42)
                .objectFit(ImageFit.Cover)
                .backgroundColor(AppColors.PRIMARY_SOFT)
              Text('点击更换头像（换照将重置真人/相册认证）')
                .fontSize(12)
                .fontColor(AppColors.PRIMARY)
            }
            .width('100%')
            .alignItems(HorizontalAlign.Center)
            .onClick(() => {
              this.pickAvatar();
            })

            this.fieldInput('昵称（≤6字）', this.nickname, 6, (v: string) => {
              this.nickname = v;
            })
            this.fieldInput('生日（YYYY-MM-DD）', this.birthday, 10, (v: string) => {
              this.birthday = v;
            })
            this.fieldInput('身高（cm）', this.heightCm, 3, (v: string) => {
              this.heightCm = v;
            })
            this.fieldInput('情感状态（如 单身 / 保密）', this.relationship, 16, (v: string) => {
              this.relationship = v;
            })

            Row() {
              Text('职业').fontSize(14).fontColor(AppColors.SUBTLE)
              Blank()
              Text(`${this.occupation.length > 0 ? this.occupation : '请选择'} ›`)
                .fontSize(14)
                .fontColor(AppColors.INK)
            }
            .width('100%')
            .height(48)
            .padding({ left: 14, right: 14 })
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .onClick(() => {
              this.showOccSheet = true;
            })

            Row() {
              Text('常驻城市').fontSize(14).fontColor(AppColors.SUBTLE)
              Blank()
              Text(`${this.city.length > 0 ? this.city : '请选择'} ›`)
                .fontSize(14)
                .fontColor(AppColors.INK)
            }
            .width('100%')
            .height(48)
            .padding({ left: 14, right: 14 })
            .backgroundColor('#FFFFFF')
            .borderRadius(12)
            .onClick(() => {
              this.showCitySheet = true;
            })

            Column({ space: 8 }) {
              Text(`自我画像标签 (${this.tags.length}/10)`)
                .fontSize(13)
                .fontColor(AppColors.SUBTLE)
                .width('100%')
              Flex({ wrap: FlexWrap.Wrap }) {
                ForEach(this.store.bootstrap.portraitTags, (tag: string) => {
                  Text(tag)
                    .fontSize(12)
                    .fontColor(this.tags.indexOf(tag) >= 0 ? '#FFFFFF' : AppColors.INK)
                    .backgroundColor(this.tags.indexOf(tag) >= 0 ? AppColors.PRIMARY : '#FFFFFF')
                    .padding({ left: 12, right: 12, top: 6, bottom: 6 })
                    .borderRadius(14)
                    .margin({ right: 8, bottom: 8 })
                    .onClick(() => {
                      this.toggleTag(tag);
                    })
                }, (tag: string) => tag)
              }
            }.width('100%')

            TextArea({ placeholder: '个性签名', text: this.signature })
              .height(90)
              .backgroundColor('#FFFFFF')
              .borderRadius(12)
              .padding(12)
              .onChange((v: string) => {
                this.signature = v;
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
      .bindSheet($$this.showCitySheet, this.citySheet(), { height: 400 })
      .bindSheet($$this.showOccSheet, this.occupationSheet(), { height: 340 })
    }
    .hideTitleBar(true)
  }

  @Builder
  fieldInput(label: string, val: string, maxLen: number, onChangeVal: (v: string) => void) {
    Column({ space: 4 }) {
      Text(label).fontSize(12).fontColor(AppColors.SUBTLE).width('100%')
      TextInput({ text: val })
        .maxLength(maxLen)
        .height(46)
        .backgroundColor('#FFFFFF')
        .borderRadius(12)
        .padding({ left: 14, right: 14 })
        .onChange(onChangeVal)
    }.width('100%')
  }

  @Builder
  citySheet() {
    List({ space: 4 }) {
      ForEach(this.cities, (c: LocationCity) => {
        ListItem() {
          Text(`${c.initial} · ${c.name}`)
            .fontSize(15)
            .padding(12)
            .width('100%')
            .onClick(() => {
              this.city = c.name;
              this.province = c.name;
              this.showCitySheet = false;
            })
        }
      }, (c: LocationCity) => c.code + c.name)
    }.padding(16).width('100%')
  }

  @Builder
  occupationSheet() {
    List({ space: 4 }) {
      ForEach(this.store.bootstrap.occupations, (occ: string) => {
        ListItem() {
          Text(occ)
            .fontSize(15)
            .padding(12)
            .width('100%')
            .onClick(() => {
              this.occupation = occ;
              this.showOccSheet = false;
            })
        }
      }, (occ: string) => occ)
    }.padding(16).width('100%')
  }
}
