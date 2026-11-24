import { SharedVideo } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { EmptyStateView, TopNavBar } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { PickerHelper } from '../../core/native/MediaAndClipboardHelper';
import { MediaUploader } from '../../core/network/MediaUploader';
import { ApiService } from '../../services/ApiService';
import { AppStore, VideoPlayParam } from '../../state/AppStore';

@ComponentV2
export struct MyVideosPage {
  private store: AppStore = AppStore.shared();
  @Local videos: Array<SharedVideo> = [];
  @Local uploading: boolean = false;

  aboutToAppear(): void {
    this.loadVideos();
  }

  private async loadVideos(): Promise<void> {
    if (!this.store.me) {
      return;
    }
    try {
      const res = await ApiService.getUserVideos(this.store.me.userId, 1);
      this.videos = res.items ? res.items : [];
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private async uploadVideo(): Promise<void> {
    const uri = await PickerHelper.pickVideo();
    if (uri.length === 0) {
      return;
    }
    this.uploading = true;
    try {
      const buf = MediaUploader.readUriBytes(uri);
      const maxBytes = this.store.bootstrap.videoMaxMb * 1024 * 1024;
      if (buf.byteLength > maxBytes) {
        UiUtils.toast(this.getUIContext(), `视频体积不能超过 ${this.store.bootstrap.videoMaxMb}MB`);
        return;
      }
      const media = await MediaUploader.uploadBuffer(buf, 'profile_video', 'video/mp4');
      await ApiService.addVideo(media.objectKey, buf.byteLength);
      await this.loadVideos();
      UiUtils.toast(this.getUIContext(), '视频已提交人工审核');
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.uploading = false;
    }
  }

  private async removeVideo(id: number): Promise<void> {
    const ok = await UiUtils.confirm(this.getUIContext(), '删除视频', '确认删除该视频？');
    if (!ok) {
      return;
    }
    try {
      await ApiService.deleteVideo(id);
      await this.loadVideos();
      await this.store.refreshMe();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private statusLabel(st: string): string {
    switch (st) {
      case 'approved':
        return '审核通过';
      case 'rejected':
        return '未通过';
      default:
        return '待人工审核';
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '我的认证视频',
          rightText: this.uploading ? '上传中' : '+ 上传视频',
          onBack: () => {
            this.store.pathStack.pop();
          },
          onRightClick: () => {
            if (!this.uploading) {
              this.uploadVideo();
            }
          }
        })

        Text(`单个视频限制 ≤ ${this.store.bootstrap.videoMaxMb}MB，人工审核通过后点亮「视频认证」并向他人主页开放播放`)
          .fontSize(12)
          .fontColor(AppColors.SUBTLE)
          .padding({ left: 16, right: 16, top: 10, bottom: 6 })
          .width('100%')

        if (this.videos.length === 0) {
          EmptyStateView({ title: '暂无认证视频', subtitle: '点击右上角上传真实形象短视频' })
        } else {
          List({ space: 10 }) {
            ForEach(this.videos, (v: SharedVideo) => {
              ListItem() {
                Row({ space: 12 }) {
                  if (v.coverUrl.length > 0) {
                    Image(v.coverUrl).width(88).height(66).borderRadius(8).objectFit(ImageFit.Cover)
                  }
                  Column({ space: 4 }) {
                    Text(`视频 #${v.id} · ${this.statusLabel(v.status)}`)
                      .fontSize(14)
                      .fontWeight(FontWeight.Bold)
                      .fontColor(AppColors.INK)
                    if (v.reason.length > 0) {
                      Text(`备注：${v.reason}`).fontSize(12).fontColor(AppColors.SUBTLE)
                    }
                    Text(FormatUtil.formatUnixDateTime(v.createdAt)).fontSize(11).fontColor(AppColors.MUTED)
                  }.layoutWeight(1).alignItems(HorizontalAlign.Start)

                  Column({ space: 6 }) {
                    Text('播放').fontSize(12).fontColor(AppColors.PRIMARY).onClick(async () => {
                      try {
                        const play = await ApiService.playVideo(v.id);
                        this.store.pathStack.pushPathByName(RouteNames.VIDEO_PLAYER, new VideoPlayParam(v.id, play.url));
                      } catch (err) {
                        UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
                      }
                    })
                    Text('删除').fontSize(12).fontColor(AppColors.DANGER).onClick(() => {
                      this.removeVideo(v.id);
                    })
                  }
                }
                .width('100%')
                .padding(12)
                .backgroundColor('#FFFFFF')
                .borderRadius(12)
              }
            }, (v: SharedVideo) => `${v.id}-${v.status}`)
          }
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
