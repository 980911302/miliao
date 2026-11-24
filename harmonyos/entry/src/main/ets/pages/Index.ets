import { AppColors } from '../common/AppConfig';
import { RouteNames } from '../components/UiUtils';
import { WSClient, WSListeners } from '../core/network/WSClient';
import {
  AppStore,
  ChatRouteParam,
  LegalRouteParam,
  NavParamId,
  ReportRouteParam,
  RootStage,
  SocialListParam,
  VideoPlayParam
} from '../state/AppStore';
import { StorageService } from '../common/StorageService';
import { LoginPage } from './auth/LoginPage';
import { RegisterPage } from './auth/RegisterPage';
import { ResetPasswordPage } from './auth/ResetPasswordPage';
import { TourismNewsDetailPage } from './detail/TourismNewsDetailPage';
import { UserDetailPage } from './detail/UserDetailPage';
import { VideoPlayerPage } from './detail/VideoPlayerPage';
import { ChatRoomPage } from './im/ChatRoomPage';
import { LikeNotificationsPage } from './im/LikeNotificationsPage';
import { SystemNotificationsPage } from './im/SystemNotificationsPage';
import { MainTabPage } from './main/MainTabPage';
import { OnboardBasicPage } from './onboarding/OnboardBasicPage';
import { OnboardCharmPage } from './onboarding/OnboardCharmPage';
import { BlacklistPage } from './profile/BlacklistPage';
import { BindWechatPage } from './profile/BindWechatPage';
import { EditProfilePage } from './profile/EditProfilePage';
import { MyInvitationsPage } from './profile/MyInvitationsPage';
import { MyMomentsPage } from './profile/MyMomentsPage';
import { MyPhotosPage } from './profile/MyPhotosPage';
import { MyVideosPage } from './profile/MyVideosPage';
import { ReportPage } from './profile/ReportPage';
import { SettingsPage } from './profile/SettingsPage';
import { LegalDocPage } from './profile/LegalDocPage';
import { SocialListPage } from './profile/SocialListPage';
import { VerifyCenterPage } from './profile/VerifyCenterPage';
import { VipCenterPage } from './profile/VipCenterPage';
import { PublishInvitationPage } from './publish/PublishInvitationPage';
import { PublishMomentPage } from './publish/PublishMomentPage';

@Entry
@ComponentV2
struct Index {
  private store: AppStore = AppStore.shared();
  private wsKickListener: WSListeners = {
    onKickOffline: (kick) => {
      this.store.handleForceSignOut(kick.message.length > 0 ? kick.message : '当前会话已下线，请重新登录');
    },
    onDeliver: () => {
      this.store.unreadTotal++;
    }
  };

  aboutToAppear(): void {
    WSClient.shared().addListener(this.wsKickListener);
    this.store.initApp();
  }

  aboutToDisappear(): void {
    WSClient.shared().removeListener(this.wsKickListener);
  }

  build() {
    Stack({ alignContent: Alignment.Top }) {
      Navigation(this.store.pathStack) {
        Column() {
          if (this.store.stage === RootStage.PRIVACY_GATE) {
            this.privacyGateView()
          } else if (this.store.stage === RootStage.SPLASH) {
            Column({ space: 12 }) {
              Text('觅聊').fontSize(36).fontWeight(FontWeight.Bold).fontColor(AppColors.PRIMARY)
              LoadingProgress().width(30).height(30).color(AppColors.PRIMARY)
            }
            .width('100%')
            .height('100%')
            .justifyContent(FlexAlign.Center)
            .backgroundColor('#FFFFFF')
          } else if (this.store.stage === RootStage.LOGIN) {
            LoginPage()
          } else if (this.store.stage === RootStage.ONBOARD_BASIC) {
            OnboardBasicPage()
          } else if (this.store.stage === RootStage.ONBOARD_CHARM) {
            OnboardCharmPage()
          } else {
            MainTabPage()
          }
        }
        .width('100%')
        .height('100%')
      }
      .hideTitleBar(true)
      .mode(NavigationMode.Stack)
      .navDestination(this.destinationRouter)

      // Synchronous Permission Usage Purpose Overlay (Huawei AGC Mandatory Compliance)
      if (this.store.permBannerTitle.length > 0) {
        Column({ space: 4 }) {
          Text(this.store.permBannerTitle)
            .fontSize(14)
            .fontWeight(FontWeight.Bold)
            .fontColor('#FFFFFF')
            .width('100%')
          Text(this.store.permBannerDesc)
            .fontSize(12)
            .lineHeight(18)
            .fontColor('#E2E8F0')
            .width('100%')
        }
        .width('92%')
        .padding(14)
        .margin({ top: 16 })
        .backgroundColor('#E60F172A')
        .borderRadius(14)
        .shadow({ radius: 16, color: '#33000000', offsetY: 6 })
      }
    }
    .width('100%')
    .height('100%')
  }

  @Builder
  privacyGateView() {
    Column() {
      Column({ space: 14 }) {
        Text('欢迎使用觅聊 · 隐私保护指引')
          .fontSize(19)
          .fontWeight(FontWeight.Bold)
          .fontColor(AppColors.INK)

        Text('本应用严格仅面向年满 18 周岁成年人提供同城交友与线下生活邀约服务。在您点击“同意并继续”前，我们不会发起任何网络请求，也不会收集设备、定位或相册信息。')
          .fontSize(13)
          .lineHeight(20)
          .fontColor(AppColors.SUBTLE)

        Text('请您在开始使用前仔细阅读并充分理解完整协议条款：')
          .fontSize(12)
          .fontColor(AppColors.MUTED)
          .width('100%')

        Row({ space: 10 }) {
          Text('《用户许可及服务协议》')
            .fontSize(13)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.PRIMARY)
            .onClick(() => {
              this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam('user_agreement'));
            })
          Text('《隐私保护政策》')
            .fontSize(13)
            .fontWeight(FontWeight.Bold)
            .fontColor(AppColors.PRIMARY)
            .onClick(() => {
              this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam('privacy_policy'));
            })
        }
        .width('100%')

        Row({ space: 12 }) {
          Button('不同意并退出')
            .type(ButtonType.Capsule)
            .height(44)
            .backgroundColor('#F1F5F9')
            .fontColor(AppColors.SUBTLE)
            .fontSize(13)
            .layoutWeight(1)
            .onClick(() => {
              StorageService.terminateApp();
            })

          Button('同意并继续')
            .type(ButtonType.Capsule)
            .height(44)
            .backgroundColor(AppColors.PRIMARY)
            .fontColor('#FFFFFF')
            .fontSize(14)
            .fontWeight(FontWeight.Bold)
            .layoutWeight(1.2)
            .onClick(() => {
              this.store.acceptPrivacyAndContinue();
            })
        }
        .width('100%')
        .padding({ top: 6 })
      }
      .width('88%')
      .padding(22)
      .backgroundColor('#FFFFFF')
      .borderRadius(22)
      .shadow({ radius: 24, color: '#1F0F172A', offsetY: 8 })
    }
    .width('100%')
    .height('100%')
    .backgroundColor(AppColors.BG)
    .justifyContent(FlexAlign.Center)
  }

  @Builder
  destinationRouter(name: string, param: Object) {
    if (name === RouteNames.REGISTER) {
      RegisterPage()
    } else if (name === RouteNames.RESET_PASSWORD) {
      ResetPasswordPage()
    } else if (name === RouteNames.USER_DETAIL) {
      UserDetailPage({ targetUserId: (param as NavParamId).id })
    } else if (name === RouteNames.TOURISM_NEWS_DETAIL) {
      TourismNewsDetailPage({ newsId: (param as NavParamId).id })
    } else if (name === RouteNames.VIDEO_PLAYER) {
      VideoPlayerPage({
        videoUrl: (param as VideoPlayParam).directUrl,
        title: (param as VideoPlayParam).title
      })
    } else if (name === RouteNames.PUBLISH_MOMENT) {
      PublishMomentPage()
    } else if (name === RouteNames.PUBLISH_INVITATION) {
      PublishInvitationPage()
    } else if (name === RouteNames.CHAT_ROOM) {
      ChatRoomPage({
        peerUserId: (param as ChatRouteParam).peerUserId,
        peerNickname: (param as ChatRouteParam).peerNickname,
        peerAvatar: (param as ChatRouteParam).peerAvatar,
        isCustomerService: (param as ChatRouteParam).isCustomerService
      })
    } else if (name === RouteNames.LIKE_NOTIFICATIONS) {
      LikeNotificationsPage()
    } else if (name === RouteNames.SYSTEM_NOTIFICATIONS) {
      SystemNotificationsPage()
    } else if (name === RouteNames.EDIT_PROFILE) {
      EditProfilePage()
    } else if (name === RouteNames.MY_PHOTOS) {
      MyPhotosPage()
    } else if (name === RouteNames.MY_VIDEOS) {
      MyVideosPage()
    } else if (name === RouteNames.MY_MOMENTS) {
      MyMomentsPage()
    } else if (name === RouteNames.MY_INVITATIONS) {
      MyInvitationsPage()
    } else if (name === RouteNames.VERIFY_CENTER) {
      VerifyCenterPage()
    } else if (name === RouteNames.BIND_WECHAT) {
      BindWechatPage()
    } else if (name === RouteNames.SOCIAL_LIST) {
      SocialListPage({ kind: (param as SocialListParam).kind })
    } else if (name === RouteNames.BLACKLIST) {
      BlacklistPage()
    } else if (name === RouteNames.REPORT) {
      ReportPage({
        targetUserId: (param as ReportRouteParam).targetUserId,
        resourceType: (param as ReportRouteParam).resourceType,
        resourceId: (param as ReportRouteParam).resourceId
      })
    } else if (name === RouteNames.VIP_CENTER) {
      VipCenterPage()
    } else if (name === RouteNames.SETTINGS) {
      SettingsPage()
    } else if (name === RouteNames.LEGAL_DOC) {
      LegalDocPage({ docType: (param as LegalRouteParam).docType })
    }
  }
}
