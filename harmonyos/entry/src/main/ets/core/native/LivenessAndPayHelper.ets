import { abilityAccessCtrl, Permissions } from '@kit.AbilityKit';
import { image } from '@kit.ImageKit';
import { iap } from '@kit.IAPKit';
import { interactiveLiveness } from '@kit.VisionKit';
import { ApiRoutes } from '../../api/ApiRoutes';
import {
  MediaCompleteRes,
  PayCreateOrderRes,
  PayHuaweiPurchase,
  PayHuaweiVerifyReq,
  PayHuaweiVerifyRes,
  PayRestoreReq,
  PayRestoreRes
} from '../../api/Models';
import { StorageService } from '../../common/StorageService';
import { AppStore } from '../../state/AppStore';
import { ApiError, HttpClient } from '../network/HttpClient';
import { MediaUploader } from '../network/MediaUploader';
import { PickerHelper } from './MediaAndClipboardHelper';

class ParsedPurchaseData {
  purchaseToken: string = '';
  purchaseOrderId: string = '';
  jwsPurchaseOrder: string = '';
  developerPayload: string = '';
}

export class LivenessHelper {
  static async captureAndUploadLivenessEvidence(): Promise<MediaCompleteRes> {
    const ctx = StorageService.getContext();
    if (ctx) {
      try {
        const atManager = abilityAccessCtrl.createAtManager();
        const tokenId = ctx.applicationInfo.accessTokenId;
        const camStatus = atManager.checkAccessTokenSync(tokenId, 'ohos.permission.CAMERA');
        if (camStatus !== abilityAccessCtrl.GrantStatus.PERMISSION_GRANTED) {
          AppStore.shared().showPermissionBanner(
            '相机权限使用说明',
            '觅聊正在申请相机权限，用于完成真人活体检测或拍摄个人认证照片，原始视频流不做后台留存。'
          );
          try {
            const perms: Array<Permissions> = ['ohos.permission.CAMERA'];
            await atManager.requestPermissionsFromUser(ctx, perms);
          } finally {
            AppStore.shared().hidePermissionBanner();
          }
        }
      } catch (_err) {
        AppStore.shared().hidePermissionBanner();
      }
    }

    if (canIUse('SystemCapability.AI.Component.LivenessDetect')) {
      try {
        const cfg: interactiveLiveness.InteractiveLivenessConfig = {
          isSilentMode: interactiveLiveness.DetectionMode.INTERACTIVE_MODE,
          actionsNum: 3,
          routeMode: interactiveLiveness.RouteRedirectionMode.BACK_MODE
        };
        const launched = await interactiveLiveness.startLivenessDetection(cfg);
        if (launched) {
          const result = await interactiveLiveness.getInteractiveLivenessResult();
          if (result.mPixelMap) {
            const packer = image.createImagePacker();
            try {
              const buf = await packer.packToData(result.mPixelMap, { format: 'image/jpeg', quality: 88 });
              return await MediaUploader.uploadBuffer(buf, 'liveness', 'image/jpeg');
            } finally {
              try {
                packer.release();
              } catch (_err) {
                // Ignore packer cleanup failure.
              }
            }
          }
        }
      } catch (_err) {
        // Fallback to selecting a live selfie image on devices/simulators without liveness capability.
      }
    }

    const picked = await PickerHelper.pickImages(1);
    if (picked.length === 0) {
      throw new ApiError(10001, '未完成活体采集');
    }
    return MediaUploader.uploadUri(picked[0], 'liveness', 'image/jpeg');
  }
}

export class PayKitHelper {
  private static extractTokenAndOrder(rawPurchaseData: string): ParsedPurchaseData {
    const out = new ParsedPurchaseData();
    try {
      const parsed = JSON.parse(rawPurchaseData) as ParsedPurchaseData;
      if (parsed.purchaseToken) {
        out.purchaseToken = parsed.purchaseToken;
      }
      if (parsed.purchaseOrderId) {
        out.purchaseOrderId = parsed.purchaseOrderId;
      }
      if (parsed.developerPayload) {
        out.developerPayload = parsed.developerPayload;
      }
      if (parsed.jwsPurchaseOrder && out.purchaseToken.length === 0) {
        out.jwsPurchaseOrder = parsed.jwsPurchaseOrder;
      }
    } catch (_err) {
      // Ignore malformed JSON; caller verifies fields before submit.
    }
    return out;
  }

  static async payWithHuaweiIAP(orderRes: PayCreateOrderRes): Promise<PayHuaweiVerifyRes> {
    const ctx = StorageService.getContext();
    if (!ctx) {
      throw new ApiError(10099, '支付上下文未初始化');
    }
    try {
      await iap.queryEnvironmentStatus(ctx);
    } catch (err) {
      throw new ApiError(10801, `当前设备暂不支持华为支付环境: ${(err as Error).message}`);
    }
    const param: iap.PurchaseParameter = {
      productId: orderRes.huaweiProductId,
      productType: iap.ProductType.CONSUMABLE,
      developerPayload: orderRes.order.orderNo
    };
    let purchaseDataRaw = '';
    try {
      const purchaseResult = await iap.createPurchase(ctx, param);
      purchaseDataRaw = purchaseResult.purchaseData;
    } catch (err) {
      throw new ApiError(10801, `华为支付未完成: ${(err as Error).message}`);
    }
    const parsed = PayKitHelper.extractTokenAndOrder(purchaseDataRaw);
    const verifyReq: PayHuaweiVerifyReq = {
      orderNo: orderRes.order.orderNo,
      purchaseData: purchaseDataRaw,
      purchaseToken: parsed.purchaseToken.length > 0 ? parsed.purchaseToken : purchaseDataRaw,
      signature: ''
    };
    const verified = await HttpClient.request<PayHuaweiVerifyRes>(
      'POST',
      ApiRoutes.POST_APP_V1_PAY_HUAWEI_VERIFY,
      verifyReq
    );
    if (parsed.purchaseToken.length > 0 && parsed.purchaseOrderId.length > 0) {
      try {
        const finishParam: iap.FinishPurchaseParameter = {
          productType: iap.ProductType.CONSUMABLE,
          purchaseToken: parsed.purchaseToken,
          purchaseOrderId: parsed.purchaseOrderId
        };
        await iap.finishPurchase(ctx, finishParam);
      } catch (_err) {
        // Verification already succeeded on server.
      }
    }
    return verified;
  }

  static async restoreHuaweiPurchases(): Promise<PayRestoreRes> {
    const ctx = StorageService.getContext();
    if (!ctx) {
      return { orders: [] };
    }
    try {
      await iap.queryEnvironmentStatus(ctx);
      const queryParam: iap.QueryPurchasesParameter = {
        productType: iap.ProductType.CONSUMABLE,
        queryType: iap.PurchaseQueryType.UNFINISHED
      };
      const res = await iap.queryPurchases(ctx, queryParam);
      const items: Array<PayHuaweiPurchase> = [];
      if (res.purchaseDataList) {
        for (let i = 0; i < res.purchaseDataList.length; i++) {
          const raw = res.purchaseDataList[i];
          const parsed = PayKitHelper.extractTokenAndOrder(raw);
          if (parsed.purchaseToken.length > 0) {
            items.push({
              orderNo: parsed.developerPayload,
              purchaseData: raw,
              purchaseToken: parsed.purchaseToken,
              signature: ''
            });
          }
        }
      }
      if (items.length === 0) {
        return { orders: [] };
      }
      const req: PayRestoreReq = { purchases: items };
      return HttpClient.request<PayRestoreRes>('POST', ApiRoutes.POST_APP_V1_PAY_HUAWEI_RESTORE, req);
    } catch (_err) {
      return { orders: [] };
    }
  }

  static async openAlipayOrder(alipayOrderString: string): Promise<boolean> {
    const ctx = StorageService.getContext();
    if (!ctx || alipayOrderString.length === 0) {
      return false;
    }
    try {
      const encoded = encodeURIComponent(alipayOrderString);
      await ctx.openLink('alipays://platformapi/startapp?appId=20000067&url=' + encoded, {
        appLinkingOnly: false
      });
      return true;
    } catch (_err) {
      return false;
    }
  }
}
