import { LocationCity } from '../api/Models';
import { AppColors as Colors } from '../common/AppConfig';
import { FormatUtil } from '../common/FormatUtil';
import { ApiError } from '../core/network/HttpClient';
import { ApiService } from '../services/ApiService';
import { AppStore } from '../state/AppStore';

export class RouteNames {
  static readonly REGISTER: string = 'RegisterPage';
  static readonly RESET_PASSWORD: string = 'ResetPasswordPage';
  static readonly USER_DETAIL: string = 'UserDetailPage';
  static readonly TOURISM_NEWS_DETAIL: string = 'TourismNewsDetailPage';
  static readonly VIDEO_PLAYER: string = 'VideoPlayerPage';
  static readonly PUBLISH_MOMENT: string = 'PublishMomentPage';
  static readonly PUBLISH_INVITATION: string = 'PublishInvitationPage';
  static readonly CHAT_ROOM: string = 'ChatRoomPage';
  static readonly LIKE_NOTIFICATIONS: string = 'LikeNotificationsPage';
  static readonly SYSTEM_NOTIFICATIONS: string = 'SystemNotificationsPage';
  static readonly EDIT_PROFILE: string = 'EditProfilePage';
  static readonly MY_PHOTOS: string = 'MyPhotosPage';
  static readonly MY_VIDEOS: string = 'MyVideosPage';
  static readonly MY_MOMENTS: string = 'MyMomentsPage';
  static readonly MY_INVITATIONS: string = 'MyInvitationsPage';
  static readonly VERIFY_CENTER: string = 'VerifyCenterPage';
  static readonly BIND_WECHAT: string = 'BindWechatPage';
  static readonly SOCIAL_LIST: string = 'SocialListPage';
  static readonly BLACKLIST: string = 'BlacklistPage';
  static readonly REPORT: string = 'ReportPage';
  static readonly VIP_CENTER: string = 'VipCenterPage';
  static readonly SETTINGS: string = 'SettingsPage';
  static readonly LEGAL_DOC: string = 'LegalDocPage';
}

export class UiUtils {
  static errorText(err: Object | Error): string {
    if (err instanceof ApiError) {
      return err.message;
    }
    if (err instanceof Error) {
      return err.message;
    }
    return '操作失败，请稍后重试';
  }

  static toast(uiCtx: UIContext, message: string): void {
    try {
      uiCtx.getPromptAction().showToast({ message: message, duration: 2200 });
    } catch (_err) {
      // Ignore toast failure when UI is detaching.
    }
  }

  static async confirm(uiCtx: UIContext, title: string, message: string, confirmText: string = '确认'): Promise<boolean> {
    try {
      const res = await uiCtx.getPromptAction().showDialog({
        title: title,
        message: message,
        buttons: [
          { text: '取消', color: Colors.SUBTLE },
          { text: confirmText, color: Colors.PRIMARY }
        ]
      });
      return res.index === 1;
    } catch (_err) {
      return false;
    }
  }

  static async alert(uiCtx: UIContext, title: string, message: string, okText: string = '我知道了'): Promise<void> {
    try {
      await uiCtx.getPromptAction().showDialog({
        title: title,
        message: message,
        buttons: [{ text: okText, color: Colors.PRIMARY }]
      });
    } catch (_err) {
      // Ignore dialog dismiss.
    }
  }

  static async authorizeAndProceed(
    uiCtx: UIContext,
    action: string,
    targetUserId: number,
    onAllowed: () => Promise<void>
  ): Promise<void> {
    try {
      const auth = await ApiService.authorizeVip(action, targetUserId);
      if (auth.allowed) {
        if (auth.confirmationRequired) {
          const actionLabel = FormatUtil.formatActionLabel(action);
          const ok = await UiUtils.confirm(
            uiCtx,
            `确认${actionLabel}`,
            `本次操作将消耗 1 次今日${actionLabel}配额（当前剩余 ${auth.remaining} 次），是否继续？`,
            '确认使用'
          );
          if (!ok) {
            return;
          }
        }
        await onAllowed();
        return;
      }

      const jump = await UiUtils.confirm(
        uiCtx,
        '开通会员享特权',
        '当前非会员或今日次数已用完，开通 VIP / SVIP 即可解锁更高每日配额与专属特权。',
        '去开通会员'
      );
      if (jump) {
        AppStore.shared().pathStack.pushPathByName(RouteNames.VIP_CENTER, null);
      }
    } catch (err) {
      UiUtils.toast(uiCtx, UiUtils.errorText(err as Error));
    }
  }
}

export class CityCache {
  private static items: Array<LocationCity> = [];

  static async load(): Promise<Array<LocationCity>> {
    if (CityCache.items.length > 0) {
      return CityCache.items;
    }
    try {
      const res = await ApiService.getCities();
      CityCache.items = res.items ? res.items : [];
    } catch (_err) {
      CityCache.items = [
        { code: '310100', initial: 'S', name: '上海市' },
        { code: '110100', initial: 'B', name: '北京市' },
        { code: '330100', initial: 'H', name: '杭州市' },
        { code: '440100', initial: 'G', name: '广州市' },
        { code: '440300', initial: 'S', name: '深圳市' },
        { code: '510100', initial: 'C', name: '成都市' },
        { code: '320100', initial: 'N', name: '南京市' }
      ];
    }
    return CityCache.items;
  }
}
