import { SharedNews } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { FormatUtil } from '../../common/FormatUtil';
import { TopNavBar } from '../../components/CommonWidgets';
import { UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct TourismNewsDetailPage {
  @Param newsId: number = 0;
  private store: AppStore = AppStore.shared();
  @Local news: SharedNews | undefined = undefined;
  @Local loading: boolean = true;

  aboutToAppear(): void {
    this.loadDetail();
  }

  private async loadDetail(): Promise<void> {
    this.loading = true;
    try {
      const res = await ApiService.getTourismNewsDetail(this.newsId);
      this.news = res.news;
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private stripHtml(html: string): string {
    return html.replace(/<[^>]+>/g, '\n').replace(/\n+/g, '\n').trim();
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '旅游资讯详情',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        if (this.loading) {
          Column() {
            LoadingProgress().width(32).height(32).color(AppColors.PRIMARY)
          }
          .layoutWeight(1)
          .width('100%')
          .justifyContent(FlexAlign.Center)
        } else if (this.news) {
          Scroll() {
            Column({ space: 14 }) {
              Text(this.news.title)
                .fontSize(22)
                .fontWeight(FontWeight.Bold)
                .fontColor(AppColors.INK)
                .width('100%')
              Text(`发布日期：${FormatUtil.formatUnixDate(this.news.createdAt)}`)
                .fontSize(12)
                .fontColor(AppColors.MUTED)
                .width('100%')
              if (this.news.coverUrl.length > 0) {
                Image(this.news.coverUrl)
                  .width('100%')
                  .height(210)
                  .borderRadius(14)
                  .objectFit(ImageFit.Cover)
              }
              Text(this.stripHtml(this.news.content))
                .fontSize(15)
                .lineHeight(24)
                .fontColor(AppColors.INK)
                .width('100%')
            }
            .padding(18)
          }
          .layoutWeight(1)
          .width('100%')
        }
      }
      .width('100%')
      .height('100%')
      .backgroundColor('#FFFFFF')
    }
    .hideTitleBar(true)
  }
}
