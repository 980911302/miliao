import { abilityAccessCtrl, Permissions } from '@kit.AbilityKit';
import { geoLocationManager } from '@kit.LocationKit';
import { pushService } from '@kit.PushKit';
import { ApiRoutes } from '../../api/ApiRoutes';
import {
  AuthDeviceReq,
  AuthDeviceRes,
  LocationReportReq,
  LocationReportRes
} from '../../api/Models';
import { StorageService } from '../../common/StorageService';
import { AppStore } from '../../state/AppStore';
import { HttpClient } from '../network/HttpClient';

export class LocationHelper {
  static async requestPermission(autoSilent: boolean = false): Promise<boolean> {
    if (!canIUse('SystemCapability.Location.Location.Core')) {
      return false;
    }
    const ctx = StorageService.getContext();
    if (!ctx) {
      return false;
    }
    try {
      const atManager = abilityAccessCtrl.createAtManager();
      const tokenId = ctx.applicationInfo.accessTokenId;
      const approxStatus = atManager.checkAccessTokenSync(tokenId, 'ohos.permission.APPROXIMATELY_LOCATION');
      if (approxStatus === abilityAccessCtrl.GrantStatus.PERMISSION_GRANTED) {
        return true;
      }
      if (autoSilent && StorageService.isLocationPrompted()) {
        return false;
      }
      StorageService.setLocationPrompted(true);
      AppStore.shared().showPermissionBanner(
        '位置信息权限使用说明',
        '觅聊正在申请位置权限，用于推荐同城用户、计算距离及记录城市足迹；拒绝授权不影响基础浏览与私信。'
      );
      const perms: Array<Permissions> = [
        'ohos.permission.APPROXIMATELY_LOCATION',
        'ohos.permission.LOCATION'
      ];
      try {
        const res = await atManager.requestPermissionsFromUser(ctx, perms);
        for (let i = 0; i < res.authResults.length; i++) {
          if (res.authResults[i] === 0) {
            return true;
          }
        }
        return false;
      } finally {
        AppStore.shared().hidePermissionBanner();
      }
    } catch (_err) {
      AppStore.shared().hidePermissionBanner();
      return false;
    }
  }

  static async reportCurrentLocation(autoSilent: boolean = false): Promise<LocationReportRes | undefined> {
    if (!canIUse('SystemCapability.Location.Location.Core')) {
      return undefined;
    }
    if (StorageService.getToken().length === 0) {
      return undefined;
    }
    const granted = await LocationHelper.requestPermission(autoSilent);
    if (!granted) {
      return undefined;
    }
    try {
      const reqOpts: geoLocationManager.SingleLocationRequest = {
        locatingPriority: geoLocationManager.LocatingPriority.PRIORITY_LOCATING_SPEED,
        locatingTimeoutMs: 8000
      };
      const loc = await geoLocationManager.getCurrentLocation(reqOpts);
      const reportReq: LocationReportReq = {
        latitude: loc.latitude,
        longitude: loc.longitude
      };
      return await HttpClient.request<LocationReportRes>('POST', ApiRoutes.POST_APP_V1_LOCATION, reportReq);
    } catch (_err) {
      return undefined;
    }
  }
}

export class PushHelper {
  static async syncDeviceAndPushToken(): Promise<void> {
    if (StorageService.getToken().length === 0) {
      return;
    }
    let pushToken = '';
    try {
      pushToken = await pushService.getToken();
    } catch (_err) {
      // Emulator or non-HMS environment may not issue a hardware Push token; deviceId is still bound.
      pushToken = '';
    }
    const req: AuthDeviceReq = {
      deviceId: StorageService.getDeviceId(),
      pushToken: pushToken
    };
    try {
      await HttpClient.request<AuthDeviceRes>('PUT', ApiRoutes.PUT_APP_V1_AUTH_DEVICE, req);
    } catch (_err) {
      // Non-fatal; retried on next foreground session.
    }
  }
}
