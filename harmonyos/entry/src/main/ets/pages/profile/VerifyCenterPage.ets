import { VerifyStatusRes } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { TopNavBar } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { LivenessHelper } from '../../core/native/LivenessAndPayHelper';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

@ComponentV2
export struct VerifyCenterPage {
  private store: AppStore = AppStore.shared();
  @Local status: VerifyStatusRes = { realPerson: false, album: false, video: false };
  @Local running: boolean = false;

  aboutToAppear(): void {
    this.loadStatus();
  }

  private async loadStatus(): Promise<void> {
    try {
      this.status = await ApiService.getVerifyStatus();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private extractAvatarKey(): string {
    const av = this.store.me ? this.store.me.avatar : '';
    const idx = av.indexOf('/users/');
    if (idx >= 0) {
      const rest = av.slice(idx + 1);
      const q = rest.indexOf('?');
      return q >= 0 ? rest.slice(0, q) : rest;
    }
    return '';
  }

  private async startRealPersonVerify(): Promise<void> {
    const avKey = this.extractAvatarKey();
    if (avKey.length === 0) {
      UiUtils.toast(this.getUIContext(), '请先上传清晰本人正面头像后再进行真人认证');
      this.store.pathStack.pushPathByName(RouteNames.EDIT_PROFILE, null);
      return;
    }
    this.running = true;
    try {
      const q = await ApiService.checkFaceQuality(avKey);
      if (!q.passed) {
        UiUtils.toast(this.getUIContext(), q.reason.length > 0 ? q.reason : '头像人脸检测未通过');
        return;
      }
      const sess = await ApiService.startLivenessSession();
      const uploaded = await LivenessHelper.captureAndUploadLivenessEvidence();
      const verified = await ApiService.submitRealPerson(sess.sessionId, uploaded.objectKey);
      await this.loadStatus();
      await this.store.refreshMe();
      UiUtils.alert(
        this.getUIContext(),
        verified.verified ? '真人认证成功' : '认证未通过',
        verified.verified ? `人脸相似度匹配通过（分值：${verified.score}）` : `相似度仅 ${verified.score}，请保持光线充足后重试`
      );
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.running = false;
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '真实性认证中心',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        Column({ space: 12 }) {
          this.verifyCard(
            '真人头像认证',
            '对比当前头像与活体人像；换头像后需重新认证',
            this.status.realPerson,
            this.running ? '认证中...' : (this.status.realPerson ? '已认证（可重验）' : '立即认证'),
            () => {
              if (!this.running) {
                this.startRealPersonVerify();
              }
            }
          )

          this.verifyCard(
            '相册认证',
            '真人认证后上传累计满 5 张本人照片自动点亮',
            this.status.album,
            '去管理相册',
            () => {
              this.store.pathStack.pushPathByName(RouteNames.MY_PHOTOS, null);
            }
          )

          this.verifyCard(
            '视频认证',
            '上传个人真实形象视频并通过人工审核后自动点亮',
            this.status.video,
            '去上传视频',
            () => {
              this.store.pathStack.pushPathByName(RouteNames.MY_VIDEOS, null);
            }
          )
        }
        .padding(16)
        .width('100%')
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
    }
    .hideTitleBar(true)
  }

  @Builder
  verifyCard(title: string, desc: string, ok: boolean, actionText: string, onAction: () => void) {
    Row({ space: 12 }) {
      Column({ space: 4 }) {
        Row({ space: 8 }) {
          Text(title).fontSize(16).fontWeight(FontWeight.Bold).fontColor(AppColors.INK)
          Text(ok ? '已点亮' : '未认证')
            .fontSize(11)
            .fontColor('#FFFFFF')
            .backgroundColor(ok ? AppColors.ONLINE : AppColors.MUTED)
            .padding({ left: 6, right: 6, top: 2, bottom: 2 })
            .borderRadius(6)
        }
        Text(desc).fontSize(12).fontColor(AppColors.SUBTLE)
      }.layoutWeight(1).alignItems(HorizontalAlign.Start)

      Button(actionText)
        .type(ButtonType.Capsule)
        .height(34)
        .fontSize(12)
        .backgroundColor(AppColors.PRIMARY)
        .fontColor('#FFFFFF')
        .onClick(onAction)
    }
    .width('100%')
    .padding(16)
    .backgroundColor('#FFFFFF')
    .borderRadius(14)
  }
}
