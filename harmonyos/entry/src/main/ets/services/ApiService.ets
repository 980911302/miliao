import { ApiRoutes } from '../api/ApiRoutes';
import {
  AuthChangePasswordReq,
  AuthChangePasswordRes,
  AuthDeactivateReq,
  AuthDeactivateRes,
  AuthLoginReq,
  AuthLoginRes,
  AuthLogoutRes,
  AuthRegisterReq,
  AuthRegisterRes,
  AuthResetPasswordReq,
  AuthResetPasswordRes,
  AuthSMSReq,
  AuthSMSRes,
  BlacklistAddReq,
  BlacklistAddRes,
  BlacklistListRes,
  BlacklistRemoveRes,
  ConfigBootstrapRes,
  DiscoveryUsersRes,
  HealthHealthRes,
  ImConversationsRes,
  ImCustomerServiceRes,
  ImDeleteRes,
  ImHistoryRes,
  ImNotificationsRes,
  ImReadNotificationRes,
  ImReadReq,
  ImReadRes,
  ImStartReq,
  ImStartRes,
  InvitationCreateReq,
  InvitationCreateRes,
  InvitationDeleteRes,
  InvitationDetailRes,
  InvitationListRes,
  LocationCitiesRes,
  LocationHistoryRes,
  LocationPOISearchRes,
  MomentCreateReq,
  MomentCreateRes,
  MomentDeleteRes,
  MomentDetailRes,
  MomentLikeRes,
  MomentLikesRes,
  MomentListRes,
  MomentNewsDetailRes,
  MomentNewsRes,
  PayCreateOrderReq,
  PayCreateOrderRes,
  PayOrderDetailRes,
  PayOrdersRes,
  ReportCreateReq,
  ReportCreateRes,
  ReportMineRes,
  UserAddPhotosReq,
  UserAddPhotosRes,
  UserAddVideoReq,
  UserAddVideoRes,
  UserBindWechatReq,
  UserBindWechatRes,
  UserDeletePhotoRes,
  UserDeleteVideoRes,
  UserDetailRes,
  UserFansRes,
  UserFollowRes,
  UserFollowingRes,
  UserInteractionsRes,
  UserMeRes,
  UserOnboardBasicReq,
  UserOnboardBasicRes,
  UserOnboardCharmReq,
  UserOnboardCharmRes,
  UserPhotosRes,
  UserPlayVideoRes,
  UserPrivacyRes,
  UserUnbindWechatRes,
  UserUnfollowRes,
  UserUnlockWechatRes,
  UserUpdatePrivacyReq,
  UserUpdatePrivacyRes,
  UserUpdateProfileReq,
  UserUpdateProfileRes,
  UserVideosRes,
  UserVisitorsRes,
  VerifyFaceQualityReq,
  VerifyFaceQualityRes,
  VerifyLivenessSessionRes,
  VerifyRealPersonReq,
  VerifyRealPersonRes,
  VerifyStatusRes,
  VipAuthorizeReq,
  VipAuthorizeRes,
  VipProductsRes,
  VipStatusRes
} from '../api/Models';
import { FormatUtil, PathParam } from '../common/FormatUtil';
import { StorageService } from '../common/StorageService';
import { HttpClient, QueryParam } from '../core/network/HttpClient';

export class ApiService {
  // Public & Config
  static getHealth(): Promise<HealthHealthRes> {
    return HttpClient.request<HealthHealthRes>('GET', ApiRoutes.GET_APP_V1_PUBLIC_HEALTH);
  }

  static getBootstrap(): Promise<ConfigBootstrapRes> {
    return HttpClient.request<ConfigBootstrapRes>('GET', ApiRoutes.GET_APP_V1_PUBLIC_BOOTSTRAP);
  }

  static getCities(): Promise<LocationCitiesRes> {
    return HttpClient.request<LocationCitiesRes>('GET', ApiRoutes.GET_APP_V1_PUBLIC_LOCATION_CITIES);
  }

  // Auth
  static sendSms(phone: string, purpose: string): Promise<AuthSMSRes> {
    const req: AuthSMSReq = { phone: phone, purpose: purpose, deviceId: StorageService.getDeviceId() };
    return HttpClient.request<AuthSMSRes>('POST', ApiRoutes.POST_APP_V1_PUBLIC_AUTH_SMS, req);
  }

  static register(phone: string, password: string, code: string, agreeTerms: boolean): Promise<AuthRegisterRes> {
    const req: AuthRegisterReq = {
      phone: phone,
      password: password,
      code: code,
      deviceId: StorageService.getDeviceId(),
      agreeTerms: agreeTerms
    };
    return HttpClient.request<AuthRegisterRes>('POST', ApiRoutes.POST_APP_V1_PUBLIC_AUTH_REGISTER, req);
  }

  static login(phone: string, password: string, agreeTerms: boolean): Promise<AuthLoginRes> {
    const req: AuthLoginReq = {
      phone: phone,
      password: password,
      deviceId: StorageService.getDeviceId(),
      agreeTerms: agreeTerms
    };
    return HttpClient.request<AuthLoginRes>('POST', ApiRoutes.POST_APP_V1_PUBLIC_AUTH_LOGIN, req);
  }

  static resetPassword(phone: string, password: string, code: string): Promise<AuthResetPasswordRes> {
    const req: AuthResetPasswordReq = {
      phone: phone,
      password: password,
      code: code,
      deviceId: StorageService.getDeviceId()
    };
    return HttpClient.request<AuthResetPasswordRes>('POST', ApiRoutes.POST_APP_V1_PUBLIC_AUTH_RESET_PASSWORD, req);
  }

  static changePassword(oldPassword: string, password: string): Promise<AuthChangePasswordRes> {
    const req: AuthChangePasswordReq = { oldPassword: oldPassword, password: password };
    return HttpClient.request<AuthChangePasswordRes>('PUT', ApiRoutes.PUT_APP_V1_AUTH_PASSWORD, req);
  }

  static logout(): Promise<AuthLogoutRes> {
    return HttpClient.request<AuthLogoutRes>('POST', ApiRoutes.POST_APP_V1_AUTH_LOGOUT);
  }

  static deactivate(nickname: string): Promise<AuthDeactivateRes> {
    const req: AuthDeactivateReq = { nickname: nickname };
    return HttpClient.request<AuthDeactivateRes>('POST', ApiRoutes.POST_APP_V1_AUTH_DEACTIVATE, req);
  }

  // Onboarding & Me
  static onboardBasic(req: UserOnboardBasicReq): Promise<UserOnboardBasicRes> {
    return HttpClient.request<UserOnboardBasicRes>('PUT', ApiRoutes.PUT_APP_V1_USER_ONBOARDING_BASIC, req);
  }

  static onboardCharm(req: UserOnboardCharmReq): Promise<UserOnboardCharmRes> {
    return HttpClient.request<UserOnboardCharmRes>('PUT', ApiRoutes.PUT_APP_V1_USER_ONBOARDING_CHARM, req);
  }

  static getMe(): Promise<UserMeRes> {
    return HttpClient.request<UserMeRes>('GET', ApiRoutes.GET_APP_V1_USER_ME);
  }

  static updateProfile(req: UserUpdateProfileReq): Promise<UserUpdateProfileRes> {
    return HttpClient.request<UserUpdateProfileRes>('PUT', ApiRoutes.PUT_APP_V1_USER_ME, req);
  }

  static getUserDetail(userId: number): Promise<UserDetailRes> {
    const path = FormatUtil.replacePath(ApiRoutes.GET_APP_V1_USERS_USERID, [new PathParam('userId', userId.toString())]);
    return HttpClient.request<UserDetailRes>('GET', path);
  }

  // Verify
  static getVerifyStatus(): Promise<VerifyStatusRes> {
    return HttpClient.request<VerifyStatusRes>('GET', ApiRoutes.GET_APP_V1_VERIFY_STATUS);
  }

  static checkFaceQuality(avatarKey: string): Promise<VerifyFaceQualityRes> {
    const req: VerifyFaceQualityReq = { avatarKey: avatarKey };
    return HttpClient.request<VerifyFaceQualityRes>('POST', ApiRoutes.POST_APP_V1_VERIFY_FACE_QUALITY, req);
  }

  static startLivenessSession(): Promise<VerifyLivenessSessionRes> {
    return HttpClient.request<VerifyLivenessSessionRes>('POST', ApiRoutes.POST_APP_V1_VERIFY_LIVENESS_SESSION);
  }

  static submitRealPerson(sessionId: string, evidenceKey: string): Promise<VerifyRealPersonRes> {
    const req: VerifyRealPersonReq = { sessionId: sessionId, evidenceKey: evidenceKey };
    return HttpClient.request<VerifyRealPersonRes>('POST', ApiRoutes.POST_APP_V1_VERIFY_REAL_PERSON, req);
  }

  // Location
  static getLocationHistory(userId: number): Promise<LocationHistoryRes> {
    const path = FormatUtil.replacePath(ApiRoutes.GET_APP_V1_USERS_USERID_LOCATIONS, [new PathParam('userId', userId.toString())]);
    return HttpClient.request<LocationHistoryRes>('GET', path);
  }

  static searchPois(keyword: string, city: string, page: number = 1): Promise<LocationPOISearchRes> {
    return HttpClient.request<LocationPOISearchRes>('GET', ApiRoutes.GET_APP_V1_LOCATION_POIS, undefined, [
      new QueryParam('keyword', keyword),
      new QueryParam('city', city),
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  // Discovery
  static discoveryUsers(tab: string, page: number, pageSize: number, sex: string = '', city: string = ''): Promise<DiscoveryUsersRes> {
    return HttpClient.request<DiscoveryUsersRes>('GET', ApiRoutes.GET_APP_V1_DISCOVERY_USERS, undefined, [
      new QueryParam('tab', tab),
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', pageSize.toString()),
      new QueryParam('sex', sex),
      new QueryParam('city', city)
    ]);
  }

  // Wechat, Photos, Videos, Follow, Visitors, Interactions, Privacy
  static bindWechat(wechat: string): Promise<UserBindWechatRes> {
    const req: UserBindWechatReq = { wechat: wechat };
    return HttpClient.request<UserBindWechatRes>('PUT', ApiRoutes.PUT_APP_V1_USER_WECHAT, req);
  }

  static unbindWechat(): Promise<UserUnbindWechatRes> {
    return HttpClient.request<UserUnbindWechatRes>('DELETE', ApiRoutes.DELETE_APP_V1_USER_WECHAT);
  }

  static unlockWechat(userId: number): Promise<UserUnlockWechatRes> {
    const path = FormatUtil.replacePath(ApiRoutes.POST_APP_V1_USERS_USERID_WECHAT_UNLOCK, [new PathParam('userId', userId.toString())]);
    return HttpClient.request<UserUnlockWechatRes>('POST', path);
  }

  static getMyPhotos(): Promise<UserPhotosRes> {
    return HttpClient.request<UserPhotosRes>('GET', ApiRoutes.GET_APP_V1_USER_PHOTOS);
  }

  static addPhotos(objectKeys: Array<string>): Promise<UserAddPhotosRes> {
    const req: UserAddPhotosReq = { objectKeys: objectKeys };
    return HttpClient.request<UserAddPhotosRes>('POST', ApiRoutes.POST_APP_V1_USER_PHOTOS, req);
  }

  static deletePhoto(id: number): Promise<UserDeletePhotoRes> {
    const path = FormatUtil.replacePath(ApiRoutes.DELETE_APP_V1_USER_PHOTOS_ID, [new PathParam('id', id.toString())]);
    return HttpClient.request<UserDeletePhotoRes>('DELETE', path);
  }

  static getUserVideos(userId: number, page: number = 1): Promise<UserVideosRes> {
    const path = FormatUtil.replacePath(ApiRoutes.GET_APP_V1_USERS_USERID_VIDEOS, [new PathParam('userId', userId.toString())]);
    return HttpClient.request<UserVideosRes>('GET', path, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static addVideo(objectKey: string, sizeBytes: number): Promise<UserAddVideoRes> {
    const req: UserAddVideoReq = { objectKey: objectKey, sizeBytes: sizeBytes };
    return HttpClient.request<UserAddVideoRes>('POST', ApiRoutes.POST_APP_V1_USER_VIDEOS, req);
  }

  static deleteVideo(id: number): Promise<UserDeleteVideoRes> {
    const path = FormatUtil.replacePath(ApiRoutes.DELETE_APP_V1_USER_VIDEOS_ID, [new PathParam('id', id.toString())]);
    return HttpClient.request<UserDeleteVideoRes>('DELETE', path);
  }

  static playVideo(id: number): Promise<UserPlayVideoRes> {
    const path = FormatUtil.replacePath(ApiRoutes.POST_APP_V1_USER_VIDEOS_ID_PLAY, [new PathParam('id', id.toString())]);
    return HttpClient.request<UserPlayVideoRes>('POST', path);
  }

  static followUser(userId: number): Promise<UserFollowRes> {
    const path = FormatUtil.replacePath(ApiRoutes.POST_APP_V1_USERS_USERID_FOLLOW, [new PathParam('userId', userId.toString())]);
    return HttpClient.request<UserFollowRes>('POST', path);
  }

  static unfollowUser(userId: number): Promise<UserUnfollowRes> {
    const path = FormatUtil.replacePath(ApiRoutes.DELETE_APP_V1_USERS_USERID_FOLLOW, [new PathParam('userId', userId.toString())]);
    return HttpClient.request<UserUnfollowRes>('DELETE', path);
  }

  static getFollowing(page: number = 1): Promise<UserFollowingRes> {
    return HttpClient.request<UserFollowingRes>('GET', ApiRoutes.GET_APP_V1_USER_FOLLOWING, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static getFans(page: number = 1): Promise<UserFansRes> {
    return HttpClient.request<UserFansRes>('GET', ApiRoutes.GET_APP_V1_USER_FANS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static getVisitors(page: number = 1): Promise<UserVisitorsRes> {
    return HttpClient.request<UserVisitorsRes>('GET', ApiRoutes.GET_APP_V1_USER_VISITORS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static getInteractions(page: number = 1, action: string = ''): Promise<UserInteractionsRes> {
    return HttpClient.request<UserInteractionsRes>('GET', ApiRoutes.GET_APP_V1_USER_INTERACTIONS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20'),
      new QueryParam('action', action)
    ]);
  }

  static getPrivacy(): Promise<UserPrivacyRes> {
    return HttpClient.request<UserPrivacyRes>('GET', ApiRoutes.GET_APP_V1_USER_PRIVACY);
  }

  static updatePrivacy(req: UserUpdatePrivacyReq): Promise<UserUpdatePrivacyRes> {
    return HttpClient.request<UserUpdatePrivacyRes>('PUT', ApiRoutes.PUT_APP_V1_USER_PRIVACY, req);
  }

  // Moments & News
  static listMoments(scope: string, page: number = 1, userId: number = 0): Promise<MomentListRes> {
    return HttpClient.request<MomentListRes>('GET', ApiRoutes.GET_APP_V1_MOMENTS, undefined, [
      new QueryParam('scope', scope),
      new QueryParam('userId', userId > 0 ? userId.toString() : ''),
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static myMoments(page: number = 1): Promise<MomentListRes> {
    return HttpClient.request<MomentListRes>('GET', ApiRoutes.GET_APP_V1_USER_MOMENTS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static createMoment(req: MomentCreateReq): Promise<MomentCreateRes> {
    return HttpClient.request<MomentCreateRes>('POST', ApiRoutes.POST_APP_V1_MOMENTS, req);
  }

  static getMomentDetail(id: number): Promise<MomentDetailRes> {
    const path = FormatUtil.replacePath(ApiRoutes.GET_APP_V1_MOMENTS_ID, [new PathParam('id', id.toString())]);
    return HttpClient.request<MomentDetailRes>('GET', path);
  }

  static deleteMoment(id: number): Promise<MomentDeleteRes> {
    const path = FormatUtil.replacePath(ApiRoutes.DELETE_APP_V1_MOMENTS_ID, [new PathParam('id', id.toString())]);
    return HttpClient.request<MomentDeleteRes>('DELETE', path);
  }

  static likeMoment(id: number): Promise<MomentLikeRes> {
    const path = FormatUtil.replacePath(ApiRoutes.POST_APP_V1_MOMENTS_ID_LIKE, [new PathParam('id', id.toString())]);
    return HttpClient.request<MomentLikeRes>('POST', path);
  }

  static unlikeMoment(id: number): Promise<MomentLikeRes> {
    const path = FormatUtil.replacePath(ApiRoutes.DELETE_APP_V1_MOMENTS_ID_LIKE, [new PathParam('id', id.toString())]);
    return HttpClient.request<MomentLikeRes>('DELETE', path);
  }

  static getLikeNotifications(page: number = 1): Promise<MomentLikesRes> {
    return HttpClient.request<MomentLikesRes>('GET', ApiRoutes.GET_APP_V1_USER_LIKE_NOTIFICATIONS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static getTourismNews(page: number = 1): Promise<MomentNewsRes> {
    return HttpClient.request<MomentNewsRes>('GET', ApiRoutes.GET_APP_V1_TOURISM_NEWS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static getTourismNewsDetail(id: number): Promise<MomentNewsDetailRes> {
    const path = FormatUtil.replacePath(ApiRoutes.GET_APP_V1_TOURISM_NEWS_ID, [new PathParam('id', id.toString())]);
    return HttpClient.request<MomentNewsDetailRes>('GET', path);
  }

  // Invitations
  static listInvitations(scene: string = '', page: number = 1): Promise<InvitationListRes> {
    return HttpClient.request<InvitationListRes>('GET', ApiRoutes.GET_APP_V1_INVITATIONS, undefined, [
      new QueryParam('scene', scene),
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static myInvitations(page: number = 1): Promise<InvitationListRes> {
    return HttpClient.request<InvitationListRes>('GET', ApiRoutes.GET_APP_V1_USER_INVITATIONS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static createInvitation(req: InvitationCreateReq): Promise<InvitationCreateRes> {
    return HttpClient.request<InvitationCreateRes>('POST', ApiRoutes.POST_APP_V1_INVITATIONS, req);
  }

  static getInvitationDetail(id: number): Promise<InvitationDetailRes> {
    const path = FormatUtil.replacePath(ApiRoutes.GET_APP_V1_INVITATIONS_ID, [new PathParam('id', id.toString())]);
    return HttpClient.request<InvitationDetailRes>('GET', path);
  }

  static deleteInvitation(id: number): Promise<InvitationDeleteRes> {
    const path = FormatUtil.replacePath(ApiRoutes.DELETE_APP_V1_INVITATIONS_ID, [new PathParam('id', id.toString())]);
    return HttpClient.request<InvitationDeleteRes>('DELETE', path);
  }

  // VIP & Pay
  static getVipProducts(): Promise<VipProductsRes> {
    return HttpClient.request<VipProductsRes>('GET', ApiRoutes.GET_APP_V1_VIP_PRODUCTS);
  }

  static getVipStatus(): Promise<VipStatusRes> {
    return HttpClient.request<VipStatusRes>('GET', ApiRoutes.GET_APP_V1_VIP_STATUS);
  }

  static authorizeVip(action: string, targetUserId: number = 0): Promise<VipAuthorizeRes> {
    const req: VipAuthorizeReq = {
      action: action,
      targetUserId: targetUserId > 0 ? targetUserId : undefined
    };
    return HttpClient.request<VipAuthorizeRes>('POST', ApiRoutes.POST_APP_V1_VIP_AUTHORIZE, req);
  }

  static createOrder(productId: number, channel: string): Promise<PayCreateOrderRes> {
    const req: PayCreateOrderReq = { productId: productId, channel: channel };
    return HttpClient.request<PayCreateOrderRes>('POST', ApiRoutes.POST_APP_V1_PAY_ORDERS, req);
  }

  static getOrders(page: number = 1): Promise<PayOrdersRes> {
    return HttpClient.request<PayOrdersRes>('GET', ApiRoutes.GET_APP_V1_PAY_ORDERS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static getOrderDetail(orderNo: string): Promise<PayOrderDetailRes> {
    const path = FormatUtil.replacePath(ApiRoutes.GET_APP_V1_PAY_ORDERS_ORDERNO, [new PathParam('orderNo', orderNo)]);
    return HttpClient.request<PayOrderDetailRes>('GET', path);
  }

  // IM & Notifications
  static getConversations(page: number = 1): Promise<ImConversationsRes> {
    return HttpClient.request<ImConversationsRes>('GET', ApiRoutes.GET_APP_V1_IM_CONVERSATIONS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '50')
    ]);
  }

  static startConversation(peerUserId: number): Promise<ImStartRes> {
    const req: ImStartReq = { peerUserId: peerUserId };
    return HttpClient.request<ImStartRes>('POST', ApiRoutes.POST_APP_V1_IM_CONVERSATIONS, req);
  }

  static startCustomerService(): Promise<ImCustomerServiceRes> {
    return HttpClient.request<ImCustomerServiceRes>('POST', ApiRoutes.POST_APP_V1_IM_CUSTOMER_SERVICE);
  }

  static getHistoryMessages(peerUserId: number, beforeId: number = 0): Promise<ImHistoryRes> {
    return HttpClient.request<ImHistoryRes>('GET', ApiRoutes.GET_APP_V1_IM_MESSAGES, undefined, [
      new QueryParam('peerUserId', peerUserId.toString()),
      new QueryParam('beforeId', beforeId > 0 ? beforeId.toString() : ''),
      new QueryParam('limit', '30')
    ]);
  }

  static markConversationRead(peerUserId: number, lastReadMsgId: number): Promise<ImReadRes> {
    const req: ImReadReq = { peerUserId: peerUserId, lastReadMsgId: lastReadMsgId };
    return HttpClient.request<ImReadRes>('POST', ApiRoutes.POST_APP_V1_IM_CONVERSATIONS_READ, req);
  }

  static deleteConversation(peerUserId: number): Promise<ImDeleteRes> {
    const path = FormatUtil.replacePath(ApiRoutes.DELETE_APP_V1_IM_CONVERSATIONS_PEERUSERID, [
      new PathParam('peerUserId', peerUserId.toString())
    ]);
    return HttpClient.request<ImDeleteRes>('DELETE', path);
  }

  static getNotifications(page: number = 1): Promise<ImNotificationsRes> {
    return HttpClient.request<ImNotificationsRes>('GET', ApiRoutes.GET_APP_V1_IM_NOTIFICATIONS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static markNotificationRead(id: number): Promise<ImReadNotificationRes> {
    const path = FormatUtil.replacePath(ApiRoutes.POST_APP_V1_IM_NOTIFICATIONS_ID_READ, [new PathParam('id', id.toString())]);
    return HttpClient.request<ImReadNotificationRes>('POST', path);
  }

  // Blacklist & Reports
  static getBlacklist(page: number = 1): Promise<BlacklistListRes> {
    return HttpClient.request<BlacklistListRes>('GET', ApiRoutes.GET_APP_V1_BLACKLIST, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }

  static addBlacklist(userId: number): Promise<BlacklistAddRes> {
    const req: BlacklistAddReq = { userId: userId };
    return HttpClient.request<BlacklistAddRes>('POST', ApiRoutes.POST_APP_V1_BLACKLIST, req);
  }

  static removeBlacklist(userId: number): Promise<BlacklistRemoveRes> {
    const path = FormatUtil.replacePath(ApiRoutes.DELETE_APP_V1_BLACKLIST_USERID, [new PathParam('userId', userId.toString())]);
    return HttpClient.request<BlacklistRemoveRes>('DELETE', path);
  }

  static createReport(req: ReportCreateReq): Promise<ReportCreateRes> {
    return HttpClient.request<ReportCreateRes>('POST', ApiRoutes.POST_APP_V1_REPORTS, req);
  }

  static getMyReports(page: number = 1): Promise<ReportMineRes> {
    return HttpClient.request<ReportMineRes>('GET', ApiRoutes.GET_APP_V1_USER_REPORTS, undefined, [
      new QueryParam('page', page.toString()),
      new QueryParam('pageSize', '20')
    ]);
  }
}
