import { SharedUserCard } from '../api/Models';
import { AppColors } from '../common/AppConfig';
import { FormatUtil } from '../common/FormatUtil';
import { VerifyBadges, VipTierBadges } from './CommonWidgets';

@ComponentV2
export struct UserCardItem {
  @Require @Param user: SharedUserCard;
  @Event onSelect: (userId: number) => void = () => {};

  build() {
    Column() {
      Stack({ alignContent: Alignment.BottomStart }) {
        if (this.user.avatar.length > 0) {
          Image(this.user.avatar)
            .width('100%')
            .height(210)
            .objectFit(ImageFit.Cover)
            .borderRadius({ topLeft: 14, topRight: 14 })
        } else {
          Column() {
            Text(this.user.nickname.slice(0, 1))
              .fontSize(36)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.PRIMARY)
          }
          .width('100%')
          .height(210)
          .backgroundColor(AppColors.PRIMARY_SOFT)
          .justifyContent(FlexAlign.Center)
          .borderRadius({ topLeft: 14, topRight: 14 })
        }

        // Top-left online dot or relative time pill
        Row({ space: 4 }) {
          if (this.user.online) {
            Circle({ width: 7, height: 7 }).fill(AppColors.ONLINE)
          }
          Text(FormatUtil.formatRelativeOnline(this.user.online, this.user.lastActiveAt))
            .fontSize(10)
            .fontColor('#FFFFFF')
        }
        .backgroundColor('#66000000')
        .padding({ left: 7, right: 7, top: 3, bottom: 3 })
        .borderRadius(10)
        .position({ left: 8, top: 8 })

        // Top-right VIP/SVIP badge
        Row() {
          VipTierBadges({ vip: this.user.vip, svip: this.user.svip })
        }
        .position({ right: 8, top: 8 })

        // Bottom-left verify badges
        Row() {
          VerifyBadges({
            realPerson: this.user.realPersonVerified,
            album: this.user.albumVerified,
            video: this.user.videoVerified
          })
        }
        .padding(8)
      }
      .width('100%')

      Column({ space: 4 }) {
        Row() {
          Text(this.user.nickname.length > 0 ? this.user.nickname : `用户${this.user.userId}`)
            .fontSize(15)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.INK)
            .maxLines(1)
            .textOverflow({ overflow: TextOverflow.Ellipsis })
            .layoutWeight(1)

          if (this.user.distanceKm !== null) {
            Text(FormatUtil.formatDistance(this.user.distanceKm))
              .fontSize(11)
              .fontColor(AppColors.PRIMARY)
              .fontWeight(FontWeight.Medium)
          }
        }
        .width('100%')

        Text(`${this.user.age > 0 ? this.user.age.toString() + '岁' : ''}${this.user.heightCm > 0 ? ' · ' + this.user.heightCm.toString() + 'cm' : ''} · ${this.user.city.length > 0 ? this.user.city : this.user.ipRegion}`)
          .fontSize(11)
          .fontColor(AppColors.SUBTLE)
          .maxLines(1)
          .textOverflow({ overflow: TextOverflow.Ellipsis })
      }
      .width('100%')
      .padding({ left: 10, right: 10, top: 8, bottom: 10 })
      .alignItems(HorizontalAlign.Start)
    }
    .width('100%')
    .backgroundColor(AppColors.CARD)
    .borderRadius(14)
    .shadow({ radius: 8, color: '#0D000000', offsetY: 2 })
    .onClick(() => {
      this.onSelect(this.user.userId);
    })
  }
}
