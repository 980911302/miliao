import { curves } from '@kit.ArkUI';
import { SharedUserCard } from '../api/Models';
import { AppColors } from '../common/AppConfig';
import { FormatUtil } from '../common/FormatUtil';
import { BreathingDot, VerifyBadges, VipTierBadges } from './CommonWidgets';

@ComponentV2
export struct UserCardItem {
  @Require @Param user: SharedUserCard;
  @Event onSelect: (userId: number) => void = () => {};
  @Local cardScale: number = 1.0;

  private animatePress(down: boolean): void {
    try {
      this.getUIContext().animateTo({
        curve: curves.springMotion(0.26, 0.82)
      }, () => {
        this.cardScale = down ? 0.965 : 1.0;
      });
    } catch (_err) {
      this.cardScale = 1.0;
    }
  }

  build() {
    Stack({ alignContent: Alignment.BottomStart }) {
      if (this.user.avatar.length > 0) {
        Image(this.user.avatar)
          .width('100%')
          .height(244)
          .objectFit(ImageFit.Cover)
          .borderRadius(18)
      } else {
        Column() {
          Text(this.user.nickname.length > 0 ? this.user.nickname.slice(0, 1) : '觅')
            .fontSize(42)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.PRIMARY)
        }
        .width('100%')
        .height(244)
        .linearGradient({
          direction: GradientDirection.Bottom,
          colors: [['#FFE4E9', 0.0], ['#FFD1DC', 1.0]]
        })
        .justifyContent(FlexAlign.Center)
        .borderRadius(18)
      }

      // Smooth multi-stop bottom gradient scrim for crisp legibility
      Column()
        .width('100%')
        .height(128)
        .borderRadius({ bottomLeft: 18, bottomRight: 18 })
        .linearGradient({
          direction: GradientDirection.Bottom,
          colors: [['#00090D16', 0.0], ['#88090D16', 0.52], ['#E6090D16', 1.0]]
        })

      // Top-left frosted online/active pill
      Row({ space: 5 }) {
        if (this.user.online) {
          BreathingDot()
        } else {
          Circle({ width: 5, height: 5 }).fill('#CBD5E1')
        }
        Text(FormatUtil.formatRelativeOnline(this.user.online, this.user.lastActiveAt))
          .fontSize(10)
          .fontWeight(FontWeight.Medium)
          .fontColor('#FFFFFF')
      }
      .backgroundColor('#730F172A')
      .padding({ left: 8, right: 9, top: 4, bottom: 4 })
      .borderRadius(12)
      .position({ left: 10, top: 10 })

      // Top-right VIP/SVIP pill
      Row() {
        VipTierBadges({ vip: this.user.vip, svip: this.user.svip })
      }
      .position({ right: 10, top: 10 })

      // Bottom overlaid identity & metadata
      Column({ space: 6 }) {
        VerifyBadges({
          realPerson: this.user.realPersonVerified,
          album: this.user.albumVerified,
          video: this.user.videoVerified
        })

        Row({ space: 6 }) {
          Text(this.user.nickname.length > 0 ? this.user.nickname : `用户${this.user.userId}`)
            .fontSize(16)
            .fontWeight(FontWeight.Bold)
            .fontColor('#FFFFFF')
            .maxLines(1)
            .textOverflow({ overflow: TextOverflow.Ellipsis })
            .layoutWeight(1)

          if (this.user.age > 0) {
            Text(`${this.user.age}岁`)
              .fontSize(11)
              .fontWeight(FontWeight.Medium)
              .fontColor('#FFE4E9')
              .backgroundColor('#4DFF4D6D')
              .padding({ left: 6, right: 6, top: 2, bottom: 2 })
              .borderRadius(8)
          }
        }
        .width('100%')

        Row() {
          Text(`${this.user.city.length > 0 ? this.user.city : this.user.ipRegion}${this.user.heightCm > 0 ? ' · ' + this.user.heightCm + 'cm' : ''}`)
            .fontSize(11)
            .fontColor('#CBD5E1')
            .maxLines(1)
            .textOverflow({ overflow: TextOverflow.Ellipsis })
            .layoutWeight(1)

          if (this.user.distanceKm !== null) {
            Text(FormatUtil.formatDistance(this.user.distanceKm))
              .fontSize(11)
              .fontWeight(FontWeight.Medium)
              .fontColor('#FDA4AF')
          }
        }
        .width('100%')
      }
      .width('100%')
      .padding({ left: 12, right: 12, bottom: 12 })
      .alignItems(HorizontalAlign.Start)
    }
    .width('100%')
    .height(244)
    .borderRadius(18)
    .scale({ x: this.cardScale, y: this.cardScale })
    .shadow({ radius: 14, color: '#140F172A', offsetY: 5 })
    .onTouch((ev: TouchEvent) => {
      if (ev.type === TouchType.Down) {
        this.animatePress(true);
      } else if (ev.type === TouchType.Up || ev.type === TouchType.Cancel) {
        this.animatePress(false);
      }
    })
    .onClick(() => {
      this.onSelect(this.user.userId);
    })
  }
}
