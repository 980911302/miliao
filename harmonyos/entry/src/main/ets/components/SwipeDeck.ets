import { SharedInvitation } from '../api/Models';
import { AppColors } from '../common/AppConfig';
import { FormatUtil } from '../common/FormatUtil';
import { VerifyBadges, VipTierBadges } from './CommonWidgets';

@ComponentV2
export struct SwipeDeck {
  @Require @Param items: Array<SharedInvitation>;
  @Param currentIndex: number = 0;
  @Event onNext: () => void = () => {};
  @Event onContact: (item: SharedInvitation) => void = () => {};
  @Event onOpenUser: (userId: number) => void = () => {};

  build() {
    Column({ space: 14 }) {
      if (this.items.length === 0 || this.currentIndex >= this.items.length) {
        Column({ space: 12 }) {
          Text('暂无更多邀约卡片')
            .fontSize(16)
            .fontWeight(FontWeight.Medium)
            .fontColor(AppColors.SUBTLE)
          Text('切换顶部活动场景或点击右上角发布一条邀约吧')
            .fontSize(13)
            .fontColor(AppColors.MUTED)
        }
        .width('100%')
        .height(420)
        .backgroundColor(AppColors.CARD)
        .borderRadius(20)
        .justifyContent(FlexAlign.Center)
      } else {
        Stack({ alignContent: Alignment.Center }) {
          // 3rd layer preview card
          if (this.currentIndex + 2 < this.items.length) {
            Column()
              .width('88%')
              .height(430)
              .backgroundColor('#E2E8F0')
              .borderRadius(20)
              .translate({ y: 20 })
          }
          // 2nd layer preview card
          if (this.currentIndex + 1 < this.items.length) {
            Column()
              .width('94%')
              .height(430)
              .backgroundColor('#CBD5E1')
              .borderRadius(20)
              .translate({ y: 10 })
          }
          // Top active card
          this.activeCard(this.items[this.currentIndex])
        }
        .width('100%')
        .height(460)
        .gesture(
          PanGesture({ direction: PanDirection.Horizontal })
            .onActionEnd((ev: GestureEvent) => {
              if (Math.abs(ev.offsetX) > 70) {
                this.onNext();
              }
            })
        )

        Row({ space: 20 }) {
          Button('换一张 →')
            .type(ButtonType.Capsule)
            .backgroundColor('#FFFFFF')
            .fontColor(AppColors.SUBTLE)
            .border({ width: 1, color: '#CBD5E1' })
            .height(44)
            .layoutWeight(1)
            .onClick(() => {
              this.onNext();
            })

          Button('💬 联系 TA')
            .type(ButtonType.Capsule)
            .backgroundColor(AppColors.PRIMARY)
            .fontColor('#FFFFFF')
            .height(44)
            .layoutWeight(1)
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
          .height(430)
          .objectFit(ImageFit.Cover)
          .borderRadius(20)
      } else {
        Column() {
          Text(item.author.nickname.slice(0, 1))
            .fontSize(64)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.PRIMARY)
        }
        .width('100%')
        .height(430)
        .backgroundColor(AppColors.PRIMARY_SOFT)
        .justifyContent(FlexAlign.Center)
        .borderRadius(20)
      }

      // Dark bottom overlay gradient
      Column()
        .width('100%')
        .height(220)
        .borderRadius({ bottomLeft: 20, bottomRight: 20 })
        .linearGradient({
          direction: GradientDirection.Bottom,
          colors: [['#00000000', 0.0], ['#CC0F172A', 1.0]]
        })

      // Top scene pill
      Text(FormatUtil.formatSceneLabel(item.scene))
        .fontSize(12)
        .fontWeight(FontWeight.Bold)
        .fontColor('#FFFFFF')
        .backgroundColor(AppColors.PRIMARY)
        .padding({ left: 10, right: 10, top: 5, bottom: 5 })
        .borderRadius(12)
        .position({ left: 16, top: 16 })

      Column({ space: 6 }) {
        Row({ space: 8 }) {
          Text(item.author.nickname)
            .fontSize(20)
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

        Text(`📍 ${item.originCity} → ${item.destinationCity} · ${item.poiName}`)
          .fontSize(14)
          .fontWeight(FontWeight.Medium)
          .fontColor('#F8FAFC')

        Text(`📅 ${item.startsOn} 至 ${item.endsOn}`)
          .fontSize(12)
          .fontColor('#E2E8F0')

        Text(item.plan)
          .fontSize(13)
          .fontColor('#FFFFFF')
          .maxLines(3)
          .textOverflow({ overflow: TextOverflow.Ellipsis })
      }
      .width('100%')
      .padding(18)
      .alignItems(HorizontalAlign.Start)
    }
    .width('100%')
    .height(430)
    .borderRadius(20)
    .shadow({ radius: 14, color: '#22000000', offsetY: 6 })
  }
}
