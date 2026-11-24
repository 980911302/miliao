import { curves } from '@kit.ArkUI';
import { SharedMoment } from '../api/Models';
import { AppColors } from '../common/AppConfig';
import { FormatUtil } from '../common/FormatUtil';
import { AppIcon, VerifyBadges, VipTierBadges } from './CommonWidgets';

@ComponentV2
export struct MomentCard {
  @Require @Param item: SharedMoment;
  @Param showDelete: boolean = false;
  @Event onOpenAuthor: (userId: number) => void = () => {};
  @Event onToggleLike: (momentId: number, currentLiked: boolean) => void = () => {};
  @Event onSayHi: (authorUserId: number, nickname: string, avatar: string) => void = () => {};
  @Event onPlayVideo: (url: string) => void = () => {};
  @Event onReportAuthor: (momentId: number, authorUserId: number) => void = () => {};
  @Event onDeleteMoment: (momentId: number) => void = () => {};

  @Local likeScale: number = 1.0;

  private bounceHeart(): void {
    this.likeScale = 1.38;
    setTimeout(() => {
      try {
        this.getUIContext().animateTo({
          curve: curves.springMotion(0.28, 0.55)
        }, () => {
          this.likeScale = 1.0;
        });
      } catch (_err) {
        this.likeScale = 1.0;
      }
    }, 30);
  }

  build() {
    Column({ space: 12 }) {
      Row({ space: 10 }) {
        if (this.item.author.avatar.length > 0) {
          Image(this.item.author.avatar)
            .width(44)
            .height(44)
            .borderRadius(22)
            .objectFit(ImageFit.Cover)
            .border({ width: 1.5, color: AppColors.PRIMARY_SOFT })
            .onClick(() => {
              this.onOpenAuthor(this.item.author.userId);
            })
        } else {
          Column() {
            Text(this.item.author.nickname.length > 0 ? this.item.author.nickname.slice(0, 1) : '友')
              .fontSize(17)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.PRIMARY)
          }
          .width(44)
          .height(44)
          .borderRadius(22)
          .backgroundColor(AppColors.PRIMARY_SOFT)
          .justifyContent(FlexAlign.Center)
          .onClick(() => {
            this.onOpenAuthor(this.item.author.userId);
          })
        }

        Column({ space: 4 }) {
          Row({ space: 6 }) {
            Text(this.item.author.nickname)
              .fontSize(15)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.INK)
            VipTierBadges({ vip: this.item.author.vip, svip: this.item.author.svip })
            VerifyBadges({
              realPerson: this.item.author.realPersonVerified,
              album: this.item.author.albumVerified,
              video: this.item.author.videoVerified
            })
          }
          Text(`${FormatUtil.formatUnixDateTime(this.item.createdAt)} · ${this.item.city.length > 0 ? this.item.city : '同城'}${this.item.ipRegion.length > 0 ? ' · IP属地 ' + this.item.ipRegion : ''}`)
            .fontSize(11)
            .fontColor(AppColors.MUTED)
        }
        .layoutWeight(1)
        .alignItems(HorizontalAlign.Start)
        .onClick(() => {
          this.onOpenAuthor(this.item.author.userId);
        })

        if (this.showDelete) {
          Text('删除')
            .fontSize(12)
            .fontColor(AppColors.DANGER)
            .backgroundColor('#FEF2F2')
            .padding({ left: 10, right: 10, top: 4, bottom: 4 })
            .borderRadius(10)
            .onClick(() => {
              this.onDeleteMoment(this.item.id);
            })
        } else {
          Text('•••')
            .fontSize(14)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.MUTED)
            .padding({ left: 8, right: 6, top: 4, bottom: 4 })
            .onClick(() => {
              this.onReportAuthor(this.item.id, this.item.author.userId);
            })
        }
      }
      .width('100%')

      if (this.item.content.length > 0) {
        Text(this.item.content)
          .fontSize(15)
          .lineHeight(23)
          .fontColor(AppColors.INK)
          .width('100%')
      }

      if (this.item.kind === 'video' && this.item.mediaUrls.length > 0) {
        Stack({ alignContent: Alignment.Center }) {
          if (this.item.coverUrl.length > 0) {
            Image(this.item.coverUrl)
              .width('100%')
              .height(216)
              .objectFit(ImageFit.Cover)
              .borderRadius(14)
          } else {
            Column().width('100%').height(216).backgroundColor('#0F172A').borderRadius(14)
          }
          Row({ space: 6 }) {
            AppIcon({ src: $r('app.media.ic_play'), iconSize: 13, tint: '#FFFFFF' })
            Text('播放短视频')
              .fontSize(13)
              .fontWeight(FontWeight.Bold)
              .fontColor('#FFFFFF')
          }
          .backgroundColor('#8C090D16')
          .padding({ left: 16, right: 18, top: 9, bottom: 9 })
          .borderRadius(20)
        }
        .width('100%')
        .onClick(() => {
          this.onPlayVideo(this.item.mediaUrls[0]);
        })
      } else if (this.item.mediaUrls.length > 0) {
        Flex({ wrap: FlexWrap.Wrap, justifyContent: FlexAlign.Start }) {
          ForEach(this.item.mediaUrls, (imgUrl: string) => {
            Image(imgUrl)
              .width(this.item.mediaUrls.length === 1 ? '68%' : (this.item.mediaUrls.length === 2 ? '47%' : '31%'))
              .height(this.item.mediaUrls.length === 1 ? 210 : (this.item.mediaUrls.length === 2 ? 150 : 106))
              .objectFit(ImageFit.Cover)
              .borderRadius(12)
              .margin({ right: 6, bottom: 6 })
          }, (imgUrl: string, idx: number) => idx.toString() + '-' + imgUrl)
        }
        .width('100%')
      }

      Row() {
        Row({ space: 6 }) {
          Row() {
            AppIcon({
              src: this.item.liked ? $r('app.media.ic_heart_filled') : $r('app.media.ic_heart_outline'),
              iconSize: 15,
              tint: this.item.liked ? AppColors.PRIMARY : AppColors.SUBTLE
            })
          }
          .scale({ x: this.likeScale, y: this.likeScale })
          Text(this.item.likeCount > 0 ? this.item.likeCount.toString() : '赞')
            .fontSize(13)
            .fontWeight(FontWeight.Medium)
            .fontColor(this.item.liked ? AppColors.PRIMARY : AppColors.SUBTLE)
        }
        .backgroundColor(this.item.liked ? AppColors.PRIMARY_SOFT : '#F6F7FB')
        .padding({ left: 12, right: 12, top: 6, bottom: 6 })
        .borderRadius(16)
        .onClick(() => {
          this.bounceHeart();
          this.onToggleLike(this.item.id, this.item.liked);
        })

        Blank()

        if (!this.showDelete) {
          Row({ space: 5 }) {
            AppIcon({ src: $r('app.media.ic_send'), iconSize: 13, tint: '#FFFFFF' })
            Text('私信搭讪')
              .fontSize(12)
              .fontWeight(FontWeight.Bold)
              .fontColor('#FFFFFF')
          }
          .linearGradient({
            direction: GradientDirection.Right,
            colors: [[AppColors.PRIMARY, 0.0], [AppColors.PRIMARY_LIGHT, 1.0]]
          })
          .padding({ left: 14, right: 14, top: 7, bottom: 7 })
          .borderRadius(16)
          .shadow({ radius: 8, color: '#33FF4D6D', offsetY: 3 })
          .onClick(() => {
            this.onSayHi(this.item.author.userId, this.item.author.nickname, this.item.author.avatar);
          })
        }
      }
      .width('100%')
    }
    .width('100%')
    .padding(16)
    .backgroundColor(AppColors.CARD)
    .borderRadius(18)
    .shadow({ radius: 12, color: '#0D0F172A', offsetY: 4 })
  }
}
