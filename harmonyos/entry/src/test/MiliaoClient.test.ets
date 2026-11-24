import { describe, expect, it } from '@ohos/hypium';
import { ApiRoutes } from '../main/ets/api/ApiRoutes';
import { WSFrameType } from '../main/ets/api/WSProtocol';
import { FormatUtil, PathParam } from '../main/ets/common/FormatUtil';
import { StorageService } from '../main/ets/common/StorageService';
import { HttpClient, QueryParam } from '../main/ets/core/network/HttpClient';
import { MediaUploader } from '../main/ets/core/network/MediaUploader';
import { AppStore, RootStage } from '../main/ets/state/AppStore';

export default function miliaoClientTest() {
  describe('MiliaoClientTestSuite', () => {
    it('contract_sha_and_ws_protocol_present', 0, () => {
      expect(ApiRoutes.CONTRACT_SHA256.length).assertEqual(64);
      expect(ApiRoutes.GET_APP_V1_DISCOVERY_USERS).assertEqual('/app/v1/discovery/users');
      expect(ApiRoutes.GET_APP_V1_IM_WS).assertEqual('/app/v1/im/ws');
      expect(WSFrameType.WSFrameBlacklistBlocked).assertEqual('blacklist_blocked');
      expect(WSFrameType.WSFrameKickOffline).assertEqual('kick_offline');
    });

    it('format_util_currency_distance_and_paths', 0, () => {
      expect(FormatUtil.formatFenYuan(9900)).assertEqual('¥99');
      expect(FormatUtil.formatFenYuan(1999)).assertEqual('¥19.99');
      expect(FormatUtil.formatDistance(null)).assertEqual('');
      expect(FormatUtil.formatDistance(0.45)).assertEqual('450m');
      expect(FormatUtil.formatDistance(3.46)).assertEqual('3.5km');
      expect(FormatUtil.formatDaysLeft(null, true)).assertEqual('永久有效');
      expect(FormatUtil.formatSceneLabel('karaoke')).assertEqual('蹦迪K歌');
      const path = FormatUtil.replacePath(ApiRoutes.POST_APP_V1_USERS_USERID_WECHAT_UNLOCK, [
        new PathParam('userId', '42')
      ]);
      expect(path).assertEqual('/app/v1/users/42/wechat/unlock');
    });

    it('http_query_and_media_mime', 0, () => {
      const qs = HttpClient.buildQuery([
        new QueryParam('tab', 'recommended'),
        new QueryParam('city', ''),
        new QueryParam('page', '2')
      ]);
      expect(qs).assertEqual('?tab=recommended&page=2');
      expect(MediaUploader.inferContentType('clip.mp4', 'image/jpeg')).assertEqual('video/mp4');
      expect(MediaUploader.inferContentType('pic.png', 'image/jpeg')).assertEqual('image/png');
    });

    it('app_store_version_update_check', 0, () => {
      const store = AppStore.shared();
      store.bootstrap.latestVersion = '1.0.0';
      expect(store.hasVersionUpdate()).assertFalse();
      store.bootstrap.latestVersion = '1.2.0';
      expect(store.hasVersionUpdate()).assertTrue();
    });

    it('privacy_gate_blocks_network_before_consent', 0, async () => {
      StorageService.setTermsAgreed(false);
      const store = AppStore.shared();
      await store.initApp();
      expect(store.stage).assertEqual(RootStage.PRIVACY_GATE);
    });
  });
}
