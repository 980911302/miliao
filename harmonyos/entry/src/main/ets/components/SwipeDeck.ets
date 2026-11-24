import { curves } from '@kit.ArkUI';
import { SharedInvitation } from '../api/Models';
import { AppColors } from '../common/AppConfig';
import { FormatUtil } from '../common/FormatUtil';
import { AppIcon, demoAvatarResource, VerifyBadges, VipTierBadges } from './CommonWidgets';

@ComponentV2
export struct SwipeDeck {
  @Require @Param items: Array<SharedInvitation>;
  @Param currentIndex: number = 0;
  @Event onNext: () => void = () => {};
  @Event onContact: (item: SharedInvitation) => void = () => {};
  @Event onOpenUser: (userId: number) => void = () => {};
  @Event onReport: (invitationId: number, authorUserId: number) => void = () => {};

  @Local dragX: number = 0;
  @Local dragY: number = 0;

  private dragProgress(): number {
    return Math.min(1.0, Math.abs(this.dragX) / 130.0);
  }

  private flyOutAndAdvance(direction: number): void {
    try {
      this.getUIContext().animateTo({
        curve: curves.springMotion(0.32, 0.82)
      }, () => {
        this.dragX = direction * 420;
        this.dragY = 24;
      });
      setTimeout(() => {
        this.dragX = 0;
        this.dragY = 0;
        this.onNext();
      }, 210);
    } catch (_err) {
      this.dragX = 0;
      this.dragY = 0;
      this.onNext();
    }
  }

  private snapBack(): void {
    try {
      this.getUIContext().animateTo({
        curve: curves.springMotion(0.38, 0.72)
      }, () => {
        this.dragX = 0;
        this.dragY = 0;
      });
    } catch (_err) {
      this.dragX = 0;
      this.dragY = 0;
    }
  }

  build() {
    Column({ space: 16 }) {
      if (this.items.length === 0 || this.currentIndex >= this.items.length) {
        Column({ space: 12 }) {
          Circle({ width: 56, height: 56 })
            .fill(AppColors.PRIMARY_SOFT)
          Text('当前场景邀约已浏览完毕')
            .fontSize(16)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.INK)
          Text('切换上方场景标签或发起一条专属线下邀约')
            .fontSize(13)
            .fontColor(AppColors.MUTED)
        }
        .width('100%')
        .height(440)
        .backgroundColor(AppColors.CARD)
        .borderRadius(24)
        .shadow({ radius: 18, color: '#120F172A', offsetY: 6 })
        .justifyContent(FlexAlign.Center)
      } else {
        Stack({ alignContent: Alignment.Center }) {
          // 3rd background card with dynamic lift
          if (this.currentIndex + 2 < this.items.length) {
            Column()
              .width('100%')
              .height(436)
              .backgroundColor('#E9ECF4')
              .borderRadius(24)
              .scale({
                x: 0.88 + this.dragProgress() * 0.05,
                y: 0.88 + this.dragProgress() * 0.05
              })
              .translate({ y: 24 - this.dragProgress() * 10 })
          }

          // 2nd background card scaling smoothly toward foreground
          if (this.currentIndex + 1 < this.items.length) {
            Column()
              .width('100%')
              .height(436)
              .backgroundColor('#F2F4F9')
              .border({ width: 1, color: '#FFFFFF' })
              .borderRadius(24)
              .scale({
                x: 0.94 + this.dragProgress() * 0.06,
                y: 0.94 + this.dragProgress() * 0.06
              })
              .translate({ y: 12 - this.dragProgress() * 12 })
              .shadow({ radius: 12, color: '#0F0F172A', offsetY: 4 })
          }

          // Active interactive top card with tilt physics
          Column() {
            this.activeCard(this.items[this.currentIndex])
          }
          .width('100%')
          .translate({ x: this.dragX, y: this.dragY * 0.35 })
          .rotate({ z: 1, angle: this.dragX * 0.042 })
          .gesture(
            PanGesture({ direction: PanDirection.All })
              .onActionUpdate((ev: GestureEvent) => {
                this.dragX = ev.offsetX;
                this.dragY = ev.offsetY;
              })
              .onActionEnd((ev: GestureEvent) => {
                if (ev.offsetX > 95) {
                  this.onContact(this.items[this.currentIndex]);
                  this.snapBack();
                } else if (ev.offsetX < -95) {
                  this.flyOutAndAdvance(-1);
                } else {
                  this.snapBack();
                }
              })
          )
        }
        .width('100%')
        .height(462)

        // Tactile floating action bar
        Row({ space: 14 }) {
          Row({ space: 6 }) {
            AppIcon({ src: $r('app.media.ic_refresh'), iconSize: 15, tint: AppColors.SUBTLE })
            Text('换一位')
              .fontColor(AppColors.SUBTLE)
              .fontWeight(FontWeight.Bold)
              .fontSize(14)
          }
          .backgroundColor('#FFFFFF')
          .border({ width: 1, color: AppColors.BORDER })
          .borderRadius(24)
          .justifyContent(FlexAlign.Center)
          .height(48)
          .layoutWeight(1)
          .shadow({ radius: 10, color: '#0D0F172A', offsetY: 3 })
          .onClick(() => {
            this.flyOutAndAdvance(-1);
          })

          Row({ space: 6 }) {
            AppIcon({ src: $r('app.media.ic_send'), iconSize: 15, tint: '#FFFFFF' })
            Text('立即联系 TA')
              .fontSize(15)
              .fontWeight(FontWeight.Bold)
              .fontColor('#FFFFFF')
          }
          .height(48)
          .layoutWeight(2)
          .borderRadius(24)
          .justifyContent(FlexAlign.Center)
          .linearGradient({
            direction: GradientDirection.Right,
            colors: [[AppColors.PRIMARY, 0.0], [AppColors.PRIMARY_LIGHT, 1.0]]
          })
          .shadow({ radius: 14, color: '#40FF4D6D', offsetY: 5 })
          .onClick(() => {
            this.onContact(this.items[this.currentIndex]);
          })
        }
        .width('100%')
      }
    }
    .width('100%')
  }

  @Builder
  activeCard(item: SharedInvitation) {
    Stack({ alignContent: Alignment.BottomStart }) {
      if (item.author.avatar.length > 0) {
        Image(item.author.avatar)
          .width('100%')
          .height(436)
          .objectFit(ImageFit.Cover)
          .borderRadius(24)
      } else {
        Image(demoAvatarResource(item.author.userId))
          .width('100%')
          .height(436)
          .objectFit(ImageFit.Cover)
          .borderRadius(24)
      }

      // Rich bottom gradient overlay
      Column()
        .width('100%')
        .height(250)
        .borderRadius({ bottomLeft: 24, bottomRight: 24 })
        .linearGradient({
          direction: GradientDirection.Bottom,
          colors: [['#00090D16', 0.0], ['#99090D16', 0.48], ['#F2090D16', 1.0]]
        })

      // Top-left frosted scene tag
      Row({ space: 6 }) {
        Circle({ width: 6, height: 6 }).fill('#FFFFFF')
        Text(FormatUtil.formatSceneLabel(item.scene))
          .fontSize(12)
          .fontWeight(FontWeight.Bold)
          .fontColor('#FFFFFF')
      }
      .linearGradient({
        direction: GradientDirection.Right,
        colors: [[AppColors.PRIMARY, 0.0], [AppColors.PRIMARY_LIGHT, 1.0]]
      })
      .padding({ left: 12, right: 12, top: 6, bottom: 6 })
      .borderRadius(14)
      .position({ left: 16, top: 16 })

      // Top-right UGC Report / Block Action Pill (Huawei AGC 2-tap UGC Moderation Requirement)
      Text('举报 / 屏蔽')
        .fontSize(11)
        .fontWeight(FontWeight.Medium)
        .fontColor('#FFFFFF')
        .backgroundColor('#730F172A')
        .padding({ left: 10, right: 10, top: 6, bottom: 6 })
        .borderRadius(14)
        .position({ right: 16, top: 16 })
        .onClick(() => {
          this.onReport(item.id, item.author.userId);
        })

      // Directional drag stamp feedback
      if (this.dragX > 30) {
        Text('感兴趣 · 联系TA')
          .fontSize(14)
          .fontWeight(FontWeight.Bold)
          .fontColor('#10B981')
          .border({ width: 2, color: '#10B981', radius: 8 })
          .padding({ left: 10, right: 10, top: 4, bottom: 4 })
          .opacity(Math.min(1, this.dragX / 95))
          .rotate({ z: 1, angle: -12 })
          .position({ left: 20, top: 64 })
      } else if (this.dragX < -30) {
        Text('换一张')
          .fontSize(14)
          .fontWeight(FontWeight.Bold)
          .fontColor('#FDA4AF')
          .border({ width: 2, color: '#FDA4AF', radius: 8 })
          .padding({ left: 10, right: 10, top: 4, bottom: 4 })
          .opacity(Math.min(1, Math.abs(this.dragX) / 95))
          .rotate({ z: 1, angle: 12 })
          .position({ right: 20, top: 64 })
      }

      // Route & Author metadata card
      Column({ space: 8 }) {
        Row({ space: 8 }) {
          Text(item.author.nickname)
            .fontSize(22)
            .fontWeight(FontWeight.Bold)
            .fontColor('#FFFFFF')
          VipTierBadges({ vip: item.author.vip, svip: item.author.svip })
          VerifyBadges({
            realPerson: item.author.realPersonVerified,
            album: item.author.albumVerified,
            video: item.author.videoVerified
          })
        }
        .onClick(() => {
          this.onOpenUser(item.author.userId);
        })

        // Frosted route pill
        Row({ space: 8 }) {
          Text(item.originCity)
            .fontSize(13)
            .fontWeight(FontWeight.Bold)
            .fontColor('#FFFFFF')
          Text('→')
            .fontSize(13)
            .fontColor(AppColors.PRIMARY_LIGHT)
          Text(item.destinationCity)
            .fontSize(13)
            .fontWeight(FontWeight.Bold)
            .fontColor('#FFFFFF')
          Text(`· ${item.poiName}`)
            .fontSize(12)
            .fontColor('#E2E8F0')
            .maxLines(1)
            .textOverflow({ overflow: TextOverflow.Ellipsis })
            .layoutWeight(1)
        }
        .width('100%')
        .backgroundColor('#33FFFFFF')
        .padding({ left: 12, right: 12, top: 7, bottom: 7 })
        .borderRadius(12)

        Text(`${item.startsOn} 至 ${item.endsOn}`)
          .fontSize(12)
          .fontColor('#FDA4AF')
          .fontWeight(FontWeight.Medium)

        Text(item.plan)
          .fontSize(14)
          .lineHeight(20)
          .fontColor('#F8FAFC')
          .maxLines(3)
          .textOverflow({ overflow: TextOverflow.Ellipsis })
      }
      .width('100%')
      .padding(20)
      .alignItems(HorizontalAlign.Start)
    }
    .width('100%')
    .height(436)
    .borderRadius(24)
    .shadow({ radius: 22, color: '#26090D16', offsetY: 8 })
  }
}
