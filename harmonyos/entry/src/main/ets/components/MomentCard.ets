import { SharedMoment } from '../api/Models';
import { AppColors } from '../common/AppConfig';
import { FormatUtil } from '../common/FormatUtil';
import { VerifyBadges, VipTierBadges } from './CommonWidgets';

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

  build() {
    Column({ space: 10 }) {
      Row({ space: 10 }) {
        if (this.item.author.avatar.length > 0) {
          Image(this.item.author.avatar)
            .width(42)
            .height(42)
            .borderRadius(21)
            .objectFit(ImageFit.Cover)
            .onClick(() => {
              this.onOpenAuthor(this.item.author.userId);
            })
        } else {
          Column() {
            Text(this.item.author.nickname.slice(0, 1))
              .fontSize(16)
              .fontWeight(FontWeight.Bold)
              .fontColor(AppColors.PRIMARY)
          }
          .width(42)
          .height(42)
          .borderRadius(21)
          .backgroundColor(AppColors.PRIMARY_SOFT)
          .justifyContent(FlexAlign.Center)
          .onClick(() => {
            this.onOpenAuthor(this.item.author.userId);
          })
        }

        Column({ space: 3 }) {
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
          Text(`${FormatUtil.formatUnixDateTime(this.item.createdAt)} · ${this.item.city.length > 0 ? this.item.city : '未知城市'}${this.item.ipRegion.length > 0 ? ' · IP:' + this.item.ipRegion : ''}`)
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
            .padding({ left: 8, right: 8, top: 4, bottom: 4 })
            .onClick(() => {
              this.onDeleteMoment(this.item.id);
            })
        } else {
          Text('•••')
            .fontSize(14)
            .fontColor(AppColors.MUTED)
            .padding({ left: 8, right: 8, top: 4, bottom: 4 })
            .onClick(() => {
              this.onReportAuthor(this.item.id, this.item.author.userId);
            })
        }
      }
      .width('100%')

      if (this.item.content.length > 0) {
        Text(this.item.content)
          .fontSize(14)
          .lineHeight(21)
          .fontColor(AppColors.INK)
          .width('100%')
      }

      if (this.item.kind === 'video' && this.item.mediaUrls.length > 0) {
        Stack({ alignContent: Alignment.Center }) {
          if (this.item.coverUrl.length > 0) {
            Image(this.item.coverUrl)
              .width('100%')
              .height(210)
              .objectFit(ImageFit.Cover)
              .borderRadius(12)
          } else {
            Column().width('100%').height(210).backgroundColor('#0F172A').borderRadius(12)
          }
          Text('▶ 播放视频')
            .fontSize(14)
            .fontWeight(FontWeight.Bold)
            .fontColor('#FFFFFF')
            .backgroundColor('#80000000')
            .padding({ left: 16, right: 16, top: 8, bottom: 8 })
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
              .width(this.item.mediaUrls.length === 1 ? '66%' : '31%')
              .height(this.item.mediaUrls.length === 1 ? 200 : 104)
              .objectFit(ImageFit.Cover)
              .borderRadius(8)
              .margin({ right: 6, bottom: 6 })
          }, (imgUrl: string, idx: number) => idx.toString() + '-' + imgUrl)
        }
        .width('100%')
      }

      Row() {
        Row({ space: 6 }) {
          Text(this.item.liked ? '❤️ 已赞' : '🤍 点赞')
            .fontSize(13)
            .fontColor(this.item.liked ? AppColors.PRIMARY : AppColors.SUBTLE)
          Text(this.item.likeCount.toString())
            .fontSize(13)
            .fontColor(this.item.liked ? AppColors.PRIMARY : AppColors.SUBTLE)
        }
        .padding({ top: 6, bottom: 6, right: 16 })
        .onClick(() => {
          this.onToggleLike(this.item.id, this.item.liked);
        })

        Blank()

        if (!this.showDelete) {
          Text('💬 打招呼')
            .fontSize(12)
            .fontWeight(FontWeight.Medium)
            .fontColor(AppColors.PRIMARY)
            .backgroundColor(AppColors.PRIMARY_SOFT)
            .padding({ left: 12, right: 12, top: 6, bottom: 6 })
            .borderRadius(14)
            .onClick(() => {
              this.onSayHi(this.item.author.userId, this.item.author.nickname, this.item.author.avatar);
            })
        }
      }
      .width('100%')
    }
    .width('100%')
    .padding(14)
    .backgroundColor(AppColors.CARD)
    .borderRadius(14)
  }
}
