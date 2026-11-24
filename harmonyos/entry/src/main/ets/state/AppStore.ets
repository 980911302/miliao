import {
  ConfigBootstrapRes,
  ConfigFeatureSwitches,
  SharedProfile,
  SharedQuota,
  VipStatusRes
} from '../api/Models';
import { AppConfig } from '../common/AppConfig';
import { StorageService } from '../common/StorageService';
import { LocationHelper, PushHelper } from '../core/native/LocationAndPushHelper';
import { PayKitHelper } from '../core/native/LivenessAndPayHelper';
import { WSClient } from '../core/network/WSClient';
import { ApiService } from '../services/ApiService';

export enum RootStage {
  PRIVACY_GATE = 'privacy_gate',
  SPLASH = 'splash',
  LOGIN = 'login',
  ONBOARD_BASIC = 'onboard_basic',
  ONBOARD_CHARM = 'onboard_charm',
  MAIN = 'main'
}

export class LegalRouteParam {
  docType: string = 'privacy_policy';

  constructor(docType: string) {
    this.docType = docType;
  }
}

export class NavParamId {
  id: number = 0;

  constructor(id: number) {
    this.id = id;
  }
}

export class ChatRouteParam {
  peerUserId: number = 0;
  peerNickname: string = '';
  peerAvatar: string = '';
  isCustomerService: boolean = false;

  constructor(peerUserId: number, peerNickname: string, peerAvatar: string, isCustomerService: boolean = false) {
    this.peerUserId = peerUserId;
    this.peerNickname = peerNickname;
    this.peerAvatar = peerAvatar;
    this.isCustomerService = isCustomerService;
  }
}

export class ReportRouteParam {
  targetUserId: number = 0;
  resourceType: string = 'user';
  resourceId: number = 0;

  constructor(targetUserId: number, resourceType: string = 'user', resourceId: number = 0) {
    this.targetUserId = targetUserId;
    this.resourceType = resourceType;
    this.resourceId = resourceId;
  }
}

export class SocialListParam {
  kind: string = 'following';

  constructor(kind: string) {
    this.kind = kind;
  }
}

export class VideoPlayParam {
  videoId: number = 0;
  directUrl: string = '';
  title: string = '';

  constructor(videoId: number, directUrl: string = '', title: string = '视频播放') {
    this.videoId = videoId;
    this.directUrl = directUrl;
    this.title = title;
  }
}

export class AuthorityPromptState {
  visible: boolean = false;
  action: string = '';
  targetUserId: number = 0;
  title: string = '';
  message: string = '';
  needVip: boolean = false;
  remaining: number = 0;
  onConfirmed?: () => void;
}

const DEFAULT_SWITCHES: ConfigFeatureSwitches = {
  chatAuthority: false,
  dynamicAuthority: false,
  filterAuthority: false,
  harmonyAliPay: false,
  videoAuthority: false,
  visitorAuthority: false,
  vxAuthority: false
};

const DEFAULT_QUOTA: SharedQuota = {
  chatRemaining: 0,
  femaleChatRemaining: 0,
  resetsAt: 0,
  videoRemaining: 0,
  wechatRemaining: 0
};

@ObservedV2
export class AppStore {
  private static instance: AppStore | undefined = undefined;

  @Trace stage: RootStage = RootStage.SPLASH;
  @Trace bootstrap: ConfigBootstrapRes = {
    customerServiceUserId: 0,
    icp: '',
    latestVersion: AppConfig.CLIENT_VERSION,
    notice: '',
    occupations: ['互联网', '设计', '金融', '教育', '医疗', '自由职业'],
    payChannel: 'huawei_iap',
    portraitTags: ['旅行达人', '爱电影', '摄影控', '美食探索', '健身自律'],
    privacyPolicyUrl: '',
    switches: DEFAULT_SWITCHES,
    userAgreementUrl: '',
    videoMaxMb: 50
  };
  @Trace me: SharedProfile | undefined = undefined;
  @Trace vipStatus: VipStatusRes = {
    memberships: [],
    quota: DEFAULT_QUOTA
  };
  @Trace unreadTotal: number = 0;
  @Trace likeUnread: number = 0;
  @Trace currentCity: string = '';
  @Trace ipRegion: string = '';
  @Trace wsConnected: boolean = false;
  @Trace sessionNotice: string = '';
  @Trace profileVersion: number = 0;
  @Trace momentVersion: number = 0;
  @Trace invitationVersion: number = 0;
  @Trace permBannerTitle: string = '';
  @Trace permBannerDesc: string = '';

  pathStack: NavPathStack = new NavPathStack();

  static shared(): AppStore {
    if (!AppStore.instance) {
      AppStore.instance = new AppStore();
    }
    return AppStore.instance;
  }

  hasVersionUpdate(): boolean {
    const latest = this.bootstrap.latestVersion.trim();
    return latest.length > 0 && latest !== AppConfig.CLIENT_VERSION;
  }

  isMember(): boolean {
    if (!this.me) {
      return false;
    }
    return this.me.vip || this.me.svip;
  }

  showPermissionBanner(title: string, desc: string): void {
    this.permBannerTitle = title;
    this.permBannerDesc = desc;
  }

  hidePermissionBanner(): void {
    this.permBannerTitle = '';
    this.permBannerDesc = '';
  }

  async initApp(): Promise<void> {
    // Huawei AGC Compliance P0: strictly zero network / SDK initialization prior to explicit privacy consent.
    if (!StorageService.isTermsAgreed()) {
      this.stage = RootStage.PRIVACY_GATE;
      return;
    }
    await this.loadBootstrap();
    const token = StorageService.getToken();
    if (token.length === 0) {
      this.stage = RootStage.LOGIN;
      return;
    }
    await this.enterAuthenticatedState(StorageService.getOnboardingStep());
  }

  async acceptPrivacyAndContinue(): Promise<void> {
    StorageService.setTermsAgreed(true);
    this.stage = RootStage.SPLASH;
    await this.initApp();
  }

  revokePrivacyConsent(): void {
    WSClient.shared().disconnect();
    StorageService.clearAuth();
    StorageService.setTermsAgreed(false);
    this.me = undefined;
    this.unreadTotal = 0;
    this.likeUnread = 0;
    this.pathStack.clear();
    this.stage = RootStage.PRIVACY_GATE;
  }

  async loadBootstrap(): Promise<void> {
    try {
      this.bootstrap = await ApiService.getBootstrap();
    } catch (_err) {
      // Keep default bootstrap switches until backend is reachable.
    }
  }

  async enterAuthenticatedState(fallbackStep: number): Promise<void> {
    await this.loadBootstrap();
    try {
      const meRes = await ApiService.getMe();
      this.me = meRes.profile;
      StorageService.setOnboardingStep(meRes.profile.onboardingStep);
      this.currentCity = meRes.profile.city;
      this.ipRegion = meRes.profile.ipRegion;

      if (meRes.profile.onboardingStep <= 0) {
        this.stage = RootStage.ONBOARD_BASIC;
        return;
      }
      if (meRes.profile.onboardingStep === 1) {
        this.stage = RootStage.ONBOARD_CHARM;
        return;
      }

      this.stage = RootStage.MAIN;
      await this.refreshPostLoginState();
    } catch (_err) {
      if (StorageService.getToken().length === 0) {
        this.stage = RootStage.LOGIN;
      } else if (fallbackStep === 0) {
        this.stage = RootStage.ONBOARD_BASIC;
      } else if (fallbackStep === 1) {
        this.stage = RootStage.ONBOARD_CHARM;
      } else {
        this.stage = RootStage.MAIN;
      }
    }
  }

  async refreshPostLoginState(): Promise<void> {
    try {
      const vipRes = await ApiService.getVipStatus();
      this.vipStatus = vipRes;
    } catch (_err) {
      // Non-fatal.
    }
    try {
      const convRes = await ApiService.getConversations(1);
      this.unreadTotal = convRes.unreadTotal;
    } catch (_err) {
      // Non-fatal.
    }
    try {
      const likeRes = await ApiService.getLikeNotifications(1);
      this.likeUnread = likeRes.total > 0 ? likeRes.total : 0;
    } catch (_err) {
      // Non-fatal.
    }
    WSClient.shared().connect();
    PushHelper.syncDeviceAndPushToken();
    LocationHelper.reportCurrentLocation(true).then((loc) => {
      if (loc && loc.city.length > 0) {
        this.currentCity = loc.city;
        if (loc.ipRegion.length > 0) {
          this.ipRegion = loc.ipRegion;
        }
      }
    });
    PayKitHelper.restoreHuaweiPurchases().catch(() => {
      // Silent restore failure on unsupported environments.
    });
  }

  async refreshMe(): Promise<void> {
    try {
      const res = await ApiService.getMe();
      this.me = res.profile;
      this.profileVersion++;
    } catch (_err) {
      // Ignore refresh error.
    }
  }

  async refreshVip(): Promise<void> {
    try {
      this.vipStatus = await ApiService.getVipStatus();
    } catch (_err) {
      // Ignore refresh error.
    }
  }

  async refreshUnread(): Promise<void> {
    try {
      const res = await ApiService.getConversations(1);
      this.unreadTotal = res.unreadTotal;
    } catch (_err) {
      // Ignore refresh error.
    }
  }

  handleForceSignOut(reasonMessage: string = ''): void {
    WSClient.shared().disconnect();
    StorageService.clearAuth();
    this.me = undefined;
    this.unreadTotal = 0;
    this.likeUnread = 0;
    this.pathStack.clear();
    if (reasonMessage.length > 0) {
      this.sessionNotice = reasonMessage;
    }
    this.stage = RootStage.LOGIN;
  }

  async signOut(): Promise<void> {
    try {
      await ApiService.logout();
    } catch (_err) {
      // Always clear local auth on user sign out.
    }
    this.handleForceSignOut('');
  }
}
