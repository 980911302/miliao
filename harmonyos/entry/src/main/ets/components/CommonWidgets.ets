import { AppColors } from '../common/AppConfig';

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
        Text('‹ 返回')
          .fontSize(15)
          .fontColor(AppColors.INK)
          .padding({ left: 12, right: 12, top: 8, bottom: 8 })
          .onClick(() => {
            this.onBack();
          })
      } else {
        Blank().width(64)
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
          .fontSize(14)
          .fontWeight(FontWeight.Medium)
          .fontColor(AppColors.PRIMARY)
          .padding({ left: 12, right: 14, top: 8, bottom: 8 })
          .onClick(() => {
            this.onRightClick();
          })
      } else {
        Blank().width(64)
      }
    }
    .width('100%')
    .height(52)
    .backgroundColor(AppColors.CARD)
    .border({ width: { bottom: 1 }, color: AppColors.BORDER })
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
        Text('真人')
          .fontSize(10)
          .fontWeight(FontWeight.Medium)
          .fontColor('#FFFFFF')
          .backgroundColor('#0EA5E9')
          .padding({ left: 5, right: 5, top: 2, bottom: 2 })
          .borderRadius(4)
      }
      if (this.album) {
        Text('相册')
          .fontSize(10)
          .fontWeight(FontWeight.Medium)
          .fontColor('#FFFFFF')
          .backgroundColor('#10B981')
          .padding({ left: 5, right: 5, top: 2, bottom: 2 })
          .borderRadius(4)
      }
      if (this.video) {
        Text('视频')
          .fontSize(10)
          .fontWeight(FontWeight.Medium)
          .fontColor('#FFFFFF')
          .backgroundColor('#F59E0B')
          .padding({ left: 5, right: 5, top: 2, bottom: 2 })
          .borderRadius(4)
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
        Text('SVIP')
          .fontSize(10)
          .fontWeight(FontWeight.Bold)
          .fontColor(AppColors.SVIP_TEXT)
          .backgroundColor(AppColors.SVIP_BG)
          .padding({ left: 6, right: 6, top: 2, bottom: 2 })
          .borderRadius(4)
      } else if (this.vip) {
        Text('VIP')
          .fontSize(10)
          .fontWeight(FontWeight.Bold)
          .fontColor(AppColors.VIP_TEXT)
          .backgroundColor(AppColors.VIP_BG)
          .padding({ left: 6, right: 6, top: 2, bottom: 2 })
          .borderRadius(4)
      }
    }
  }
}

@ComponentV2
export struct EmptyStateView {
  @Param title: string = '暂无数据';
  @Param subtitle: string = '';

  build() {
    Column({ space: 8 }) {
      Text(this.title)
        .fontSize(15)
        .fontWeight(FontWeight.Medium)
        .fontColor(AppColors.SUBTLE)
      if (this.subtitle.length > 0) {
        Text(this.subtitle)
          .fontSize(13)
          .fontColor(AppColors.MUTED)
          .textAlign(TextAlign.Center)
      }
    }
    .width('100%')
    .padding({ top: 64, bottom: 64, left: 24, right: 24 })
    .justifyContent(FlexAlign.Center)
  }
}
