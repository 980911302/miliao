import { SharedInvitation } from '../../api/Models';
import { AppConfig, AppColors, SceneOption } from '../../common/AppConfig';
import { AppIcon } from '../../components/CommonWidgets';
import { SwipeDeck } from '../../components/SwipeDeck';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, ChatRouteParam, NavParamId, ReportRouteParam } from '../../state/AppStore';

@ComponentV2
export struct InvitationTabView {
  @Local store: AppStore = AppStore.shared();
  @Local activeScene: string = 'travel';
  @Local items: Array<SharedInvitation> = [];
  @Local cardIndex: number = 0;
  @Local loading: boolean = false;

  @Monitor('store.invitationVersion')
  onInvitationChanged(): void {
    this.loadInvitations();
  }

  aboutToAppear(): void {
    this.loadInvitations();
  }

  private async loadInvitations(): Promise<void> {
    this.loading = true;
    try {
      const res = await ApiService.listInvitations(this.activeScene, 1);
      this.items = res.items ? res.items : [];
      this.cardIndex = 0;
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.loading = false;
    }
  }

  private nextCard(): void {
    if (this.items.length === 0) {
      return;
    }
    if (this.cardIndex + 1 >= this.items.length) {
      this.loadInvitations();
    } else {
      this.cardIndex++;
    }
  }

  private async contactAuthor(item: SharedInvitation): Promise<void> {
    const uid = item.author.userId;
    await UiUtils.authorizeAndProceed(this.getUIContext(), 'chat', uid, async () => {
      await ApiService.startConversation(uid);
      this.store.pathStack.pushPathByName(
        RouteNames.CHAT_ROOM,
        new ChatRouteParam(uid, item.author.nickname, item.author.avatar)
      );
    });
  }

  private async handleReportOrBlock(invitationId: number, authorUserId: number): Promise<void> {
    try {
      const res = await this.getUIContext().getPromptAction().showDialog({
        title: '内容反馈与屏蔽',
        message: '如发现虚假、低俗或违规邀约，请提交举报或屏蔽发布者',
        buttons: [
          { text: '取消', color: AppColors.SUBTLE },
          { text: '举报该邀约', color: AppColors.PRIMARY },
          { text: '拉黑发布者', color: AppColors.DANGER }
        ]
      });
      if (res.index === 1) {
        this.store.pathStack.pushPathByName(
          RouteNames.REPORT,
          new ReportRouteParam(authorUserId, 'invitation', invitationId)
        );
      } else if (res.index === 2) {
        await ApiService.addBlacklist(authorUserId);
        UiUtils.toast(this.getUIContext(), '已加入小黑屋屏蔽');
        this.loadInvitations();
      }
    } catch (_err) {
      // Dismissed.
    }
  }

  build() {
    Column() {
      Row() {
        Text('线下生活邀约')
          .fontSize(20)
          .fontWeight(FontWeight.Bold)
          .fontColor(AppColors.INK)
        Blank()
        Row({ space: 4 }) {
          AppIcon({ src: $r('app.media.ic_plus'), iconSize: 13, tint: '#FFFFFF' })
          Text('发布邀约')
            .fontSize(13)
            .fontWeight(FontWeight.Medium)
            .fontColor('#FFFFFF')
        }
        .linearGradient({
          direction: GradientDirection.Right,
          colors: [[AppColors.PRIMARY, 0.0], [AppColors.PRIMARY_LIGHT, 1.0]]
        })
        .padding({ left: 12, right: 12, top: 6, bottom: 6 })
        .borderRadius(16)
        .onClick(() => {
          this.store.pathStack.pushPathByName(RouteNames.PUBLISH_INVITATION, null);
        })
      }
      .width('100%')
      .height(54)
      .padding({ left: 16, right: 16 })
      .backgroundColor('#FFFFFF')

      Scroll() {
        Row({ space: 8 }) {
          ForEach(AppConfig.SCENES, (sc: SceneOption) => {
            Row({ space: 6 }) {
              Circle({ width: 6, height: 6 })
                .fill(this.activeScene === sc.key ? '#FFFFFF' : sc.accent)
              Text(sc.label)
                .fontSize(13)
                .fontWeight(this.activeScene === sc.key ? FontWeight.Bold : FontWeight.Medium)
                .fontColor(this.activeScene === sc.key ? '#FFFFFF' : AppColors.INK)
            }
            .backgroundColor(this.activeScene === sc.key ? AppColors.INK : '#FFFFFF')
            .border({ width: 1, color: this.activeScene === sc.key ? AppColors.INK : AppColors.BORDER })
            .padding({ left: 13, right: 14, top: 8, bottom: 8 })
            .borderRadius(18)
            .onClick(() => {
              if (this.activeScene !== sc.key) {
                try {
                  this.getUIContext().animateTo({ duration: 200, curve: Curve.FastOutSlowIn }, () => {
                    this.activeScene = sc.key;
                  });
                } catch (_err) {
                  this.activeScene = sc.key;
                }
                this.loadInvitations();
              }
            })
          }, (sc: SceneOption) => sc.key)
        }
        .padding({ left: 16, right: 16, top: 8, bottom: 12 })
      }
      .scrollable(ScrollDirection.Horizontal)
      .scrollBar(BarState.Off)
      .width('100%')
      .backgroundColor('#FFFFFF')
      .border({ width: { bottom: 1 }, color: AppColors.BORDER })

      Column() {
        if (this.loading && this.items.length === 0) {
          LoadingProgress().width(34).height(34).color(AppColors.PRIMARY)
        } else {
          SwipeDeck({
            items: this.items,
            currentIndex: this.cardIndex,
            onNext: () => {
              this.nextCard();
            },
            onContact: (item: SharedInvitation) => {
              this.contactAuthor(item);
            },
            onOpenUser: (uid: number) => {
              this.store.pathStack.pushPathByName(RouteNames.USER_DETAIL, new NavParamId(uid));
            },
            onReport: (invId: number, authorUid: number) => {
              this.handleReportOrBlock(invId, authorUid);
            }
          })
        }
      }
      .layoutWeight(1)
      .width('100%')
      .padding({ left: 16, right: 16, top: 14 })
      .justifyContent(FlexAlign.Start)
    }
    .width('100%')
    .height('100%')
    .backgroundColor(AppColors.BG)
  }
}
