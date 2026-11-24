import { ReportCreateReq, SharedReport } from '../../api/Models';
import { AppColors } from '../../common/AppConfig';
import { TopNavBar } from '../../components/CommonWidgets';
import { UiUtils } from '../../components/UiUtils';
import { PickerHelper } from '../../core/native/MediaAndClipboardHelper';
import { MediaUploader } from '../../core/network/MediaUploader';
import { ApiService } from '../../services/ApiService';
import { AppStore } from '../../state/AppStore';

class EvidenceItem {
  key: string = '';
  url: string = '';

  constructor(key: string, url: string) {
    this.key = key;
    this.url = url;
  }
}

@ComponentV2
export struct ReportPage {
  @Param targetUserId: number = 0;
  @Param resourceType: string = 'user';
  @Param resourceId: number = 0;
  private store: AppStore = AppStore.shared();

  @Local selectedType: string = 'user';
  @Local content: string = '';
  @Local evidences: Array<EvidenceItem> = [];
  @Local myReports: Array<SharedReport> = [];
  @Local uploading: boolean = false;
  @Local submitting: boolean = false;

  aboutToAppear(): void {
    this.selectedType = this.resourceType.length > 0 ? this.resourceType : 'user';
    this.loadHistory();
  }

  private async loadHistory(): Promise<void> {
    try {
      const res = await ApiService.getMyReports(1);
      this.myReports = res.items ? res.items : [];
    } catch (_err) {
      // Ignore history fetch failure.
    }
  }

  private async addEvidence(): Promise<void> {
    const remain = 4 - this.evidences.length;
    if (remain <= 0) {
      return;
    }
    const uris = await PickerHelper.pickImages(remain);
    if (uris.length === 0) {
      return;
    }
    this.uploading = true;
    try {
      const next = this.evidences.slice();
      for (let i = 0; i < uris.length; i++) {
        const res = await MediaUploader.uploadUri(uris[i], 'report_evidence');
        next.push(new EvidenceItem(res.objectKey, res.url));
      }
      this.evidences = next;
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.uploading = false;
    }
  }

  private async submitReport(): Promise<void> {
    if (this.content.trim().length < 4) {
      UiUtils.toast(this.getUIContext(), '请详细描述举报原因（至少 4 个字）');
      return;
    }
    this.submitting = true;
    try {
      const keys: Array<string> = [];
      for (let i = 0; i < this.evidences.length; i++) {
        keys.push(this.evidences[i].key);
      }
      const req: ReportCreateReq = {
        targetUserId: this.targetUserId,
        resourceType: this.selectedType,
        resourceId: this.resourceId > 0 ? this.resourceId : undefined,
        content: this.content.trim(),
        evidenceKeys: keys
      };
      await ApiService.createReport(req);
      UiUtils.toast(this.getUIContext(), '举报投诉已提交，客服将尽快核实处理');
      this.store.pathStack.pop();
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    } finally {
      this.submitting = false;
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '举报与投诉工单',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        Scroll() {
          Column({ space: 14 }) {
            Text('举报类型').fontSize(13).fontColor(AppColors.SUBTLE).width('100%')
            Flex({ wrap: FlexWrap.Wrap }) {
              this.typeChip('wechat', '微信号加不上/虚假')
              this.typeChip('user', '个人资料/照片异常')
              this.typeChip('moment', '违规动态')
              this.typeChip('invitation', '违规线下邀约')
              this.typeChip('video', '违规短视频')
              this.typeChip('message', '聊天骚扰/广告')
            }

            TextArea({ placeholder: '请描述具体问题，如微信号无法搜索添加可申请退还今日次数...', text: this.content })
              .height(120)
              .backgroundColor('#FFFFFF')
              .borderRadius(12)
              .padding(12)
              .onChange((v: string) => {
                this.content = v;
              })

            Column({ space: 8 }) {
              Text(`截图证据（已选 ${this.evidences.length}/4）`)
                .fontSize(13)
                .fontColor(AppColors.SUBTLE)
                .width('100%')
              Row({ space: 8 }) {
                ForEach(this.evidences, (ev: EvidenceItem) => {
                  Image(ev.url).width(72).height(72).borderRadius(8).objectFit(ImageFit.Cover)
                }, (ev: EvidenceItem) => ev.key)

                if (this.evidences.length < 4) {
                  Column() {
                    Text(this.uploading ? '...' : '+ 截图').fontSize(12).fontColor(AppColors.PRIMARY)
                  }
                  .width(72)
                  .height(72)
                  .borderRadius(8)
                  .backgroundColor(AppColors.PRIMARY_SOFT)
                  .justifyContent(FlexAlign.Center)
                  .onClick(() => {
                    if (!this.uploading) {
                      this.addEvidence();
                    }
                  })
                }
              }
            }.width('100%')

            Button(this.submitting ? '提交中...' : '提交举报')
              .type(ButtonType.Capsule)
              .backgroundColor(AppColors.PRIMARY)
              .fontColor('#FFFFFF')
              .width('100%')
              .height(48)
              .enabled(!this.submitting && !this.uploading)
              .onClick(() => {
                this.submitReport();
              })

            if (this.myReports.length > 0) {
              Column({ space: 8 }) {
                Text('我的近期投诉记录')
                  .fontSize(14)
                  .fontWeight(FontWeight.Bold)
                  .fontColor(AppColors.INK)
                  .width('100%')
                  .padding({ top: 10 })

                ForEach(this.myReports, (r: SharedReport) => {
                  Column({ space: 4 }) {
                    Text(`工单 #${r.id} · ${r.status === 'resolved' ? '已处理' : '处理中'}`)
                      .fontSize(13)
                      .fontWeight(FontWeight.Medium)
                      .fontColor(AppColors.INK)
                      .width('100%')
                    Text(r.content).fontSize(12).fontColor(AppColors.SUBTLE).width('100%')
                    if (r.resolution.length > 0) {
                      Text(`处理结果：${r.resolution}`).fontSize(12).fontColor(AppColors.ONLINE).width('100%')
                    }
                  }
                  .width('100%')
                  .padding(12)
                  .backgroundColor('#FFFFFF')
                  .borderRadius(10)
                }, (r: SharedReport) => r.id.toString())
              }
            }
          }
          .padding(16)
        }
        .layoutWeight(1)
        .width('100%')
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
    }
    .hideTitleBar(true)
  }

  @Builder
  typeChip(val: string, label: string) {
    Text(label)
      .fontSize(12)
      .fontColor(this.selectedType === val ? '#FFFFFF' : AppColors.INK)
      .backgroundColor(this.selectedType === val ? AppColors.PRIMARY : '#FFFFFF')
      .padding({ left: 12, right: 12, top: 7, bottom: 7 })
      .borderRadius(14)
      .margin({ right: 8, bottom: 8 })
      .onClick(() => {
        this.selectedType = val;
      })
  }
}
