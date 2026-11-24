import { SharedPhoto } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { EmptyStateView, TopNavBar } from '../../components/CommonWidgets';
import { UiUtils } from '../../components/UiUtils';
import { PickerHelper } from '../../core/native/MediaAndClipboardHelper';
import { MediaUploader } from '../../core/network/MediaUploader';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct MyPhotosPage {
  private store: AppStore = AppStore.shared();
  @Local photos: Array<SharedPhoto> = [];
  @Local uploading: boolean = false;

  aboutToAppear(): void {
    this.loadPhotos();
  }

  private async loadPhotos(): Promise<void> {
    try {
      const res = await ApiService.getMyPhotos();
      this.photos = res.items ? res.items : [];
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private async uploadPhotos(): Promise<void> {
    const uris = await PickerHelper.pickImages(5);
    if (uris.length === 0) {
      return;
    }
    this.uploading = true;
    try {
      const keys: Array<string> = [];
      for (let i = 0; i < uris.length; i++) {
        const res = await MediaUploader.uploadUri(uris[i], 'photo');
        keys.push(res.objectKey);
      }
      const added = await ApiService.addPhotos(keys);
      this.photos = added.items ? added.items : [];
      await this.store.refreshMe();
      UiUtils.toast(this.getUIContext(), '照片已保存并完成本人人脸匹配校验');
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.uploading = false;
    }
  }

  private async removePhoto(id: number): Promise<void> {
    const ok = await UiUtils.confirm(this.getUIContext(), '删除照片', '确认从个人相册删除该照片？');
    if (!ok) {
      return;
    }
    try {
      await ApiService.deletePhoto(id);
      await this.loadPhotos();
      await this.store.refreshMe();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '我的相册',
          rightText: this.uploading ? '上传中' : '+ 上传',
          onBack: () => {
            this.store.pathStack.pop();
          },
          onRightClick: () => {
            if (!this.uploading) {
              this.uploadPhotos();
            }
          }
        })

        Text('真人认证后上传累计满 5 张本人照片即可自动点亮「相册认证」')
          .fontSize(12)
          .fontColor(AppColors.SUBTLE)
          .padding({ left: 16, right: 16, top: 10, bottom: 6 })
          .width('100%')

        if (this.photos.length === 0) {
          EmptyStateView({ title: '相册暂无照片', subtitle: '点击右上角“+ 上传”添加个人生活照' })
        } else {
          Grid() {
            ForEach(this.photos, (ph: SharedPhoto) => {
              GridItem() {
                Stack({ alignContent: Alignment.TopEnd }) {
                  Image(ph.url)
                    .width('100%')
                    .height(150)
                    .borderRadius(10)
                    .objectFit(ImageFit.Cover)

                  Row({ space: 4 }) {
                    if (ph.faceMatched) {
                      Text('本人照')
                        .fontSize(10)
                        .fontColor('#FFFFFF')
                        .backgroundColor(AppColors.ONLINE)
                        .padding({ left: 5, right: 5, top: 2, bottom: 2 })
                        .borderRadius(4)
                    }
                    Text('删')
                      .fontSize(11)
                      .fontColor('#FFFFFF')
                      .backgroundColor('#99000000')
                      .padding({ left: 6, right: 6, top: 2, bottom: 2 })
                      .borderRadius(4)
                      .onClick(() => {
                        this.removePhoto(ph.id);
                      })
                  }.padding(6)
                }
              }
            }, (ph: SharedPhoto) => `${ph.id}-${ph.faceMatched}`)
          }
          .columnsTemplate('1fr 1fr 1fr')
          .columnsGap(8)
          .rowsGap(8)
          .padding(12)
          .layoutWeight(1)
          .width('100%')
        }
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
    }
    .hideTitleBar(true)
  }
}
