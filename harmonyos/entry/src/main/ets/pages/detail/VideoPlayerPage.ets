import { TopNavBar } from '../../components/CommonWidgets';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct VideoPlayerPage {
  @Param videoUrl: string = '';
  @Param title: string = '视频播放';
  private store: AppStore = AppStore.shared();
  private controller: VideoController = new VideoController();

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: this.title,
          onBack: () => {
            this.controller.stop();
            this.store.pathStack.pop();
          }
        })

        Column() {
          if (this.videoUrl.length > 0) {
            Video({
              src: this.videoUrl,
              controller: this.controller
            })
              .width('100%')
              .height('100%')
              .autoPlay(true)
              .controls(true)
              .objectFit(ImageFit.Contain)
          } else {
            Text('视频地址无效').fontSize(15).fontColor('#FFFFFF')
          }
        }
        .layoutWeight(1)
        .width('100%')
        .backgroundColor('#000000')
        .justifyContent(FlexAlign.Center)
      }
      .width('100%')
      .height('100%')
    }
    .hideTitleBar(true)
  }
}
