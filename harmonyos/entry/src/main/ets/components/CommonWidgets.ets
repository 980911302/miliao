import { curves } from '@kit.ArkUI';
import { AppColors } from '../common/AppConfig';

export function demoAvatarResource(userId: number): Resource {
  const idx = Math.abs(userId) % 4;
  if (idx === 0) {
    return $r('app.media.demo_user_1');
  }
  if (idx === 1) {
    return $r('app.media.demo_user_2');
  }
  if (idx === 2) {
    return $r('app.media.demo_user_3');
  }
  return $r('app.media.demo_user_4');
}

@ComponentV2
export struct AppIcon {
  @Require @Param src: Resource;
  @Param iconSize: number = 18;
  @Param tint: string = AppColors.INK;

  build() {
    Image(this.src)
      .width(this.iconSize)
      .height(this.iconSize)
      .fillColor(this.tint)
      .objectFit(ImageFit.Contain)
  }
}

@ComponentV2
export struct TopNavBar {
  @Param title: string = '';
  @Param showBack: boolean = true;
  @Param rightText: string = '';
  @Event onBack: () => void = () => {};
  @Event onRightClick: () => void = () => {};

  build() {
    Row() {
      if (this.showBack) {
        Row({ space: 4 }) {
          Text('‹')
            .fontSize(22)
            .fontWeight(FontWeight.Medium)
            .fontColor(AppColors.INK)
          Text('返回')
            .fontSize(14)
            .fontColor(AppColors.INK)
        }
        .padding({ left: 14, right: 12, top: 8, bottom: 8 })
        .onClick(() => {
          this.onBack();
        })
      } else {
        Blank().width(68)
      }

      Text(this.title)
        .fontSize(17)
        .fontWeight(FontWeight.Bold)
        .fontColor(AppColors.INK)
        .layoutWeight(1)
        .textAlign(TextAlign.Center)
        .maxLines(1)
        .textOverflow({ overflow: TextOverflow.Ellipsis })

      if (this.rightText.length > 0) {
        Text(this.rightText)
          .fontSize(13)
          .fontWeight(FontWeight.Bold)
          .fontColor(AppColors.PRIMARY)
          .backgroundColor(AppColors.PRIMARY_SOFT)
          .padding({ left: 12, right: 12, top: 6, bottom: 6 })
          .borderRadius(14)
          .margin({ right: 14 })
          .onClick(() => {
            this.onRightClick();
          })
      } else {
        Blank().width(68)
      }
    }
    .width('100%')
    .height(54)
    .backgroundColor('#FAFFFFFF')
    .backgroundBlurStyle(BlurStyle.Thin)
    .border({ width: { bottom: 0.5 }, color: AppColors.BORDER })
  }
}

@ComponentV2
export struct BreathingDot {
  @Local pulseScale: number = 1.0;
  @Local pulseAlpha: number = 0.65;

  aboutToAppear(): void {
    setTimeout(() => {
      try {
        this.getUIContext().animateTo({
          duration: 1400,
          curve: Curve.EaseInOut,
          iterations: -1,
          playMode: PlayMode.Alternate
        }, () => {
          this.pulseScale = 1.65;
          this.pulseAlpha = 0.12;
        });
      } catch (_err) {
        // Ignore animation error when offscreen.
      }
    }, 60);
  }

  build() {
    Stack({ alignContent: Alignment.Center }) {
      Circle({ width: 9, height: 9 })
        .fill(AppColors.ONLINE)
        .scale({ x: this.pulseScale, y: this.pulseScale })
        .opacity(this.pulseAlpha)
      Circle({ width: 6, height: 6 })
        .fill(AppColors.ONLINE)
    }
    .width(10)
    .height(10)
  }
}

@ComponentV2
export struct VerifyBadges {
  @Param realPerson: boolean = false;
  @Param album: boolean = false;
  @Param video: boolean = false;

  build() {
    Row({ space: 4 }) {
      if (this.realPerson) {
        Row({ space: 3 }) {
          AppIcon({ src: $r('app.media.ic_shield_check'), iconSize: 11, tint: '#FFFFFF' })
          Text('真人')
            .fontSize(10)
            .fontWeight(FontWeight.Medium)
            .fontColor('#FFFFFF')
        }
        .linearGradient({
          direction: GradientDirection.Right,
          colors: [['#0284C7', 0.0], ['#38BDF8', 1.0]]
        })
        .padding({ left: 6, right: 6, top: 2, bottom: 2 })
        .borderRadius(6)
      }
      if (this.album) {
        Row({ space: 3 }) {
          AppIcon({ src: $r('app.media.ic_gallery_check'), iconSize: 11, tint: '#FFFFFF' })
          Text('相册')
            .fontSize(10)
            .fontWeight(FontWeight.Medium)
            .fontColor('#FFFFFF')
        }
        .backgroundColor('#059669')
        .padding({ left: 6, right: 6, top: 2, bottom: 2 })
        .borderRadius(6)
      }
      if (this.video) {
        Row({ space: 3 }) {
          AppIcon({ src: $r('app.media.ic_video_badge'), iconSize: 11, tint: '#FFFFFF' })
          Text('视频')
            .fontSize(10)
            .fontWeight(FontWeight.Medium)
            .fontColor('#FFFFFF')
        }
        .backgroundColor('#D97706')
        .padding({ left: 6, right: 6, top: 2, bottom: 2 })
        .borderRadius(6)
      }
    }
  }
}

@ComponentV2
export struct VipTierBadges {
  @Param vip: boolean = false;
  @Param svip: boolean = false;

  build() {
    Row({ space: 4 }) {
      if (this.svip) {
        Row({ space: 3 }) {
          AppIcon({ src: $r('app.media.ic_crown'), iconSize: 11, tint: AppColors.SVIP_GOLD })
          Text('SVIP')
            .fontSize(10)
            .fontWeight(FontWeight.Bold)
            .letterSpacing(0.4)
            .fontColor(AppColors.SVIP_GOLD)
        }
        .backgroundColor(AppColors.SVIP_DARK)
        .border({ width: 0.5, color: '#80F6D365' })
        .padding({ left: 6, right: 7, top: 2, bottom: 2 })
        .borderRadius(6)
      } else if (this.vip) {
        Row({ space: 3 }) {
          AppIcon({ src: $r('app.media.ic_gem'), iconSize: 10, tint: '#FFFFFF' })
          Text('VIP')
            .fontSize(10)
            .fontWeight(FontWeight.Bold)
            .fontColor('#FFFFFF')
        }
        .linearGradient({
          direction: GradientDirection.Right,
          colors: [['#7C3AED', 0.0], ['#A855F7', 1.0]]
        })
        .padding({ left: 6, right: 7, top: 2, bottom: 2 })
        .borderRadius(6)
      }
    }
  }
}

@ComponentV2
export struct EmptyStateView {
  @Param title: string = '暂无数据';
  @Param subtitle: string = '';
  @Local floatY: number = 0;

  aboutToAppear(): void {
    try {
      this.getUIContext().animateTo({
        duration: 1800,
        curve: curves.springMotion(0.6, 0.85),
        iterations: -1,
        playMode: PlayMode.Alternate
      }, () => {
        this.floatY = -5;
      });
    } catch (_err) {
      // Ignore offscreen animation.
    }
  }

  build() {
    Column({ space: 10 }) {
      Stack({ alignContent: Alignment.Center }) {
        Circle({ width: 64, height: 64 })
          .fill(AppColors.PRIMARY_SOFT)
        Circle({ width: 28, height: 28 })
          .stroke(AppColors.PRIMARY)
          .strokeWidth(2.5)
          .fill('#00000000')
      }
      .translate({ y: this.floatY })
      .margin({ bottom: 4 })

      Text(this.title)
        .fontSize(15)
        .fontWeight(FontWeight.Bold)
        .fontColor(AppColors.SUBTLE)
      if (this.subtitle.length > 0) {
        Text(this.subtitle)
          .fontSize(12)
          .lineHeight(18)
          .fontColor(AppColors.MUTED)
          .textAlign(TextAlign.Center)
      }
    }
    .width('100%')
    .padding({ top: 72, bottom: 72, left: 28, right: 28 })
    .justifyContent(FlexAlign.Center)
  }
}
