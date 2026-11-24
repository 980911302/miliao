import { MomentCreateReq } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { TopNavBar } from '../../components/CommonWidgets';
import { UiUtils } from '../../components/UiUtils';
import { PickerHelper } from '../../core/native/MediaAndClipboardHelper';
import { MediaUploader } from '../../core/network/MediaUploader';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

class UploadedMediaItem {
  key: string = '';
  url: string = '';

  constructor(key: string, url: string) {
    this.key = key;
    this.url = url;
  }
}

@ComponentV2
export struct PublishMomentPage {
  private store: AppStore = AppStore.shared();
  @Local kind: string = 'text';
  @Local content: string = '';
  @Local mediaItems: Array<UploadedMediaItem> = [];
  @Local uploading: boolean = false;
  @Local submitting: boolean = false;

  private async pickImages(): Promise<void> {
    const remain = 9 - this.mediaItems.length;
    if (remain <= 0) {
      UiUtils.toast(this.getUIContext(), '最多上传 9 张图片');
      return;
    }
    const uris = await PickerHelper.pickImages(remain);
    if (uris.length === 0) {
      return;
    }
    this.uploading = true;
    try {
      const next = this.mediaItems.slice();
      for (let i = 0; i < uris.length; i++) {
        const res = await MediaUploader.uploadUri(uris[i], 'moment_image', 'image/jpeg');
        next.push(new UploadedMediaItem(res.objectKey, res.url));
      }
      this.mediaItems = next;
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.uploading = false;
    }
  }

  private async pickVideo(): Promise<void> {
    const uri = await PickerHelper.pickVideo();
    if (uri.length === 0) {
      return;
    }
    this.uploading = true;
    try {
      const buf = MediaUploader.readUriBytes(uri);
      const maxBytes = this.store.bootstrap.videoMaxMb * 1024 * 1024;
      if (buf.byteLength > maxBytes) {
        UiUtils.toast(this.getUIContext(), `视频不能超过 ${this.store.bootstrap.videoMaxMb}MB`);
        return;
      }
      const res = await MediaUploader.uploadBuffer(buf, 'moment_video', 'video/mp4');
      this.mediaItems = [new UploadedMediaItem(res.objectKey, res.coverKey.length > 0 ? res.url : '')];
      UiUtils.toast(this.getUIContext(), '视频上传成功');
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.uploading = false;
    }
  }

  private async submit(): Promise<void> {
    const text = this.content.trim();
    if (this.kind === 'text' && text.length === 0) {
      UiUtils.toast(this.getUIContext(), '写点想法再发布吧');
      return;
    }
    if (this.kind === 'image' && this.mediaItems.length === 0) {
      UiUtils.toast(this.getUIContext(), '请选择至少 1 张图片');
      return;
    }
    if (this.kind === 'video' && this.mediaItems.length !== 1) {
      UiUtils.toast(this.getUIContext(), '请选择 1 个短视频');
      return;
    }
    this.submitting = true;
    try {
      const keys: Array<string> = [];
      for (let i = 0; i < this.mediaItems.length; i++) {
        keys.push(this.mediaItems[i].key);
      }
      const req: MomentCreateReq = {
        kind: this.kind,
        content: text,
        mediaKeys: keys
      };
      await ApiService.createMoment(req);
      this.store.momentVersion++;
      UiUtils.toast(this.getUIContext(), '动态发布成功');
      this.store.pathStack.pop();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.submitting = false;
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '发布动态',
          rightText: this.submitting ? '发布中' : '发布',
          onBack: () => {
            this.store.pathStack.pop();
          },
          onRightClick: () => {
            if (!this.submitting && !this.uploading) {
              this.submit();
            }
          }
        })

        Scroll() {
          Column({ space: 14 }) {
            Row({ space: 10 }) {
              this.kindChip('text', '写发现')
              this.kindChip('image', '九宫格图文')
              this.kindChip('video', '短视频动态')
            }
            .width('100%')

            TextArea({ placeholder: '分享这一刻的旅行故事、生活日常...', text: this.content })
              .height(140)
              .backgroundColor('#FFFFFF')
              .borderRadius(14)
              .padding(14)
              .onChange((v: string) => {
                this.content = v;
              })

            if (this.kind === 'image') {
              Column({ space: 10 }) {
                Flex({ wrap: FlexWrap.Wrap }) {
                  ForEach(this.mediaItems, (item: UploadedMediaItem, idx: number) => {
                    Stack({ alignContent: Alignment.TopEnd }) {
                      Image(item.url)
                        .width(96)
                        .height(96)
                        .borderRadius(10)
                        .objectFit(ImageFit.Cover)
                      Text('✕')
                        .fontSize(11)
                        .fontColor('#FFFFFF')
                        .backgroundColor('#88000000')
                        .padding(4)
                        .borderRadius(8)
                        .onClick(() => {
                          const next: Array<UploadedMediaItem> = [];
                          for (let i = 0; i < this.mediaItems.length; i++) {
                            if (i !== idx) {
                              next.push(this.mediaItems[i]);
                            }
                          }
                          this.mediaItems = next;
                        })
                    }
                    .margin({ right: 8, bottom: 8 })
                  }, (item: UploadedMediaItem) => item.key)

                  if (this.mediaItems.length < 9) {
                    Column() {
                      Text(this.uploading ? '上传中' : `+ 图片 (${this.mediaItems.length}/9)`)
                        .fontSize(12)
                        .fontColor(AppColors.PRIMARY)
                    }
                    .width(96)
                    .height(96)
                    .borderRadius(10)
                    .backgroundColor(AppColors.PRIMARY_SOFT)
                    .justifyContent(FlexAlign.Center)
                    .onClick(() => {
                      if (!this.uploading) {
                        this.pickImages();
                      }
                    })
                  }
                }
              }
              .width('100%')
            } else if (this.kind === 'video') {
              Row() {
                Button(this.uploading ? '上传中...' : (this.mediaItems.length > 0 ? '已选视频（点击重选）' : `选择短视频（≤${this.store.bootstrap.videoMaxMb}MB）`))
                  .type(ButtonType.Capsule)
                  .backgroundColor(AppColors.PRIMARY_SOFT)
                  .fontColor(AppColors.PRIMARY)
                  .onClick(() => {
                    if (!this.uploading) {
                      this.pickVideo();
                    }
                  })
              }
              .width('100%')
            }
          }
          .padding(16)
        }
        .layoutWeight(1)
        .width('100%')
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
    }
    .hideTitleBar(true)
  }

  @Builder
  kindChip(key: string, label: string) {
    Text(label)
      .fontSize(13)
      .fontColor(this.kind === key ? '#FFFFFF' : AppColors.INK)
      .backgroundColor(this.kind === key ? AppColors.PRIMARY : '#FFFFFF')
      .padding({ left: 14, right: 14, top: 8, bottom: 8 })
      .borderRadius(16)
      .onClick(() => {
        if (this.kind !== key) {
          this.kind = key;
          this.mediaItems = [];
        }
      })
  }
}
