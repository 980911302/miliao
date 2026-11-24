import { AppConfig, AppColors } from '../../common/AppConfig';
import { StorageService } from '../../common/StorageService';
import { TopNavBar } from '../../components/CommonWidgets';
import { RouteNames, UiUtils } from '../../components/UiUtils';
import { ApiService } from '../../services/ApiService';
import { AppStore, LegalRouteParam } from '../../state/AppStore';

@ComponentV2
export struct SettingsPage {
  private store: AppStore = AppStore.shared();
  @Local hideDistance: boolean = false;
  @Local hideLocations: boolean = false;
  @Local invisibleVisit: boolean = false;
  @Local svipEffective: boolean = false;

  @Local showPasswordSheet: boolean = false;
  @Local oldPassword: string = '';
  @Local newPassword: string = '';

  @Local showDeactivateSheet: boolean = false;
  @Local confirmNickname: string = '';

  @Local showServerSheet: boolean = false;
  @Local baseUrlInput: string = StorageService.getBaseUrl();

  aboutToAppear(): void {
    this.loadPrivacy();
  }

  private async loadPrivacy(): Promise<void> {
    try {
      const res = await ApiService.getPrivacy();
      this.hideDistance = res.hideDistance;
      this.hideLocations = res.hideLocations;
      this.invisibleVisit = res.invisibleVisit;
      this.svipEffective = res.effective;
    } catch (_err) {
      // Ignore load error when offline.
    }
  }

  private async updatePrivacy(): Promise<void> {
    try {
      await ApiService.updatePrivacy({
        hideDistance: this.hideDistance,
        hideLocations: this.hideLocations,
        invisibleVisit: this.invisibleVisit
      });
      await this.loadPrivacy();
      UiUtils.toast(this.getUIContext(), 'SVIP 隐私设置已更新');
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
      await this.loadPrivacy();
    }
  }

  private async unbindWechat(): Promise<void> {
    const ok = await UiUtils.confirm(this.getUIContext(), '解绑微信号', '确定解除当前绑定的微信号？');
    if (!ok) {
      return;
    }
    try {
      await ApiService.unbindWechat();
      await this.store.refreshMe();
      UiUtils.toast(this.getUIContext(), '微信号已解绑');
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private async submitPasswordChange(): Promise<void> {
    if (this.oldPassword.length < 5 || this.newPassword.length < 5) {
      UiUtils.toast(this.getUIContext(), '密码长度需为 5-20 位');
      return;
    }
    try {
      await ApiService.changePassword(this.oldPassword, this.newPassword);
      this.showPasswordSheet = false;
      this.oldPassword = '';
      this.newPassword = '';
      UiUtils.toast(this.getUIContext(), '密码修改成功');
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  private async submitDeactivate(): Promise<void> {
    if (this.confirmNickname.trim().length === 0) {
      UiUtils.toast(this.getUIContext(), '请输入当前账号昵称以确认注销');
      return;
    }
    try {
      await ApiService.deactivate(this.confirmNickname.trim());
      this.showDeactivateSheet = false;
      this.store.handleForceSignOut('您的账号已完成注销');
    } catch (err) {
      UiUtils.toast(this.getUIContext(), UiUtils.errorText(err as Error));
    }
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: '系统与隐私设置',
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        Scroll() {
          Column({ space: 12 }) {
            // SVIP Privacy Controls
            Column({ space: 4 }) {
              Row() {
                Text('SVIP 隐私特权开关')
                  .fontSize(15)
                  .fontWeight(FontWeight.Bold)
                  .fontColor(AppColors.INK)
                Blank()
                Text(this.svipEffective ? 'SVIP 生效中' : 'SVIP 到期/未开通')
                  .fontSize(12)
                  .fontColor(this.svipEffective ? AppColors.ONLINE : AppColors.MUTED)
              }.width('100%').padding({ bottom: 6 })

              this.privacySwitchRow('对他人隐藏距离', this.hideDistance, (val: boolean) => {
                this.hideDistance = val;
                this.updatePrivacy();
              })
              this.privacySwitchRow('对他人隐藏地点足迹', this.hideLocations, (val: boolean) => {
                this.hideLocations = val;
                this.updatePrivacy();
              })
              this.privacySwitchRow('隐身访问他人主页', this.invisibleVisit, (val: boolean) => {
                this.invisibleVisit = val;
                this.updatePrivacy();
              })
            }
            .width('100%')
            .padding(16)
            .backgroundColor('#FFFFFF')
            .borderRadius(14)

            // Account Security
            Column() {
              this.actionRow('修改登录密码', '5-20 位新密码', () => {
                this.showPasswordSheet = true;
              })
              this.actionRow('一键解绑微信号', '解除微信号关联', () => {
                this.unbindWechat();
              })
              if (AppConfig.IS_DEBUG) {
                this.actionRow('开发调试服务地址', StorageService.getBaseUrl(), () => {
                  this.baseUrlInput = StorageService.getBaseUrl();
                  this.showServerSheet = true;
                })
              }
            }
            .width('100%')
            .backgroundColor('#FFFFFF')
            .borderRadius(14)

            // Compliance, Dual Checklists & Version
            Column() {
              this.actionRow('用户许可及服务协议', '完整条款', () => {
                this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam('user_agreement'));
              })
              this.actionRow('隐私保护政策', '完整条款', () => {
                this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam('privacy_policy'));
              })
              this.actionRow('VIP / SVIP 会员服务协议', '计费与权益说明', () => {
                this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam('vip_agreement'));
              })
              this.actionRow('已收集个人信息清单', '字段与用途公示', () => {
                this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam('info_checklist'));
              })
              this.actionRow('第三方共享信息清单', 'SDK 目录公示', () => {
                this.store.pathStack.pushPathByName(RouteNames.LEGAL_DOC, new LegalRouteParam('sdk_checklist'));
              })
              this.actionRow('撤回隐私政策授权', '撤回同意并退出', async () => {
                const ok = await UiUtils.confirm(
                  this.getUIContext(),
                  '撤回隐私政策授权',
                  '撤回授权后将立即退出当前登录并返回初始隐私指引页，下次使用需重新阅读同意，确定继续？',
                  '确认撤回'
                );
                if (ok) {
                  this.store.revokePrivacyConsent();
                }
              })
              this.actionRow(
                '关于觅聊与备案信息',
                this.store.hasVersionUpdate() ? `发现新版本 v${this.store.bootstrap.latestVersion}` : `当前版本 v${AppConfig.CLIENT_VERSION}`,
                () => {
                  const icpText = this.store.bootstrap.icp.length > 0 ? this.store.bootstrap.icp : '请以后台 sys.icp 配置及应用市场公示为准';
                  UiUtils.alert(
                    this.getUIContext(),
                    '关于觅聊与备案信息',
                    `应用名称：觅聊（HarmonyOS 原生版）\n当前版本：v${AppConfig.CLIENT_VERSION}\n最新版本：v${this.store.bootstrap.latestVersion}\nICP 备案号：${icpText}\n适龄提示：仅限年满 18 周岁成年人使用`
                  );
                }
              )
            }
            .width('100%')
            .backgroundColor('#FFFFFF')
            .borderRadius(14)

            Button('退出当前登录')
              .type(ButtonType.Capsule)
              .backgroundColor('#FFFFFF')
              .fontColor(AppColors.INK)
              .width('100%')
              .height(48)
              .onClick(() => {
                this.store.signOut();
              })

            Button('注销账号')
              .type(ButtonType.Capsule)
              .backgroundColor('#FEE2E2')
              .fontColor(AppColors.DANGER)
              .width('100%')
              .height(48)
              .onClick(() => {
                this.showDeactivateSheet = true;
              })
          }
          .padding(14)
        }
        .layoutWeight(1)
        .width('100%')
      }
      .width('100%')
      .height('100%')
      .backgroundColor(AppColors.BG)
      .bindSheet($$this.showPasswordSheet, this.passwordSheet(), { height: 280 })
      .bindSheet($$this.showDeactivateSheet, this.deactivateSheet(), { height: 320 })
      .bindSheet($$this.showServerSheet, this.serverSheet(), { height: 240 })
    }
    .hideTitleBar(true)
  }

  @Builder
  privacySwitchRow(label: string, val: boolean, onToggle: (next: boolean) => void) {
    Row() {
      Text(label).fontSize(14).fontColor(AppColors.INK)
      Blank()
      Toggle({ type: ToggleType.Switch, isOn: val })
        .selectedColor(AppColors.PRIMARY)
        .onChange(onToggle)
    }
    .width('100%')
    .height(46)
  }

  @Builder
  actionRow(label: string, right: string, onTap: () => void) {
    Row() {
      Text(label).fontSize(15).fontColor(AppColors.INK)
      Blank()
      Text(`${right} ›`).fontSize(12).fontColor(AppColors.MUTED).maxLines(1)
    }
    .width('100%')
    .height(50)
    .padding({ left: 16, right: 16 })
    .border({ width: { bottom: 1 }, color: AppColors.BORDER })
    .onClick(onTap)
  }

  @Builder
  passwordSheet() {
    Column({ space: 12 }) {
      Text('修改密码').fontSize(16).fontWeight(FontWeight.Bold)
      TextInput({ placeholder: '原密码', text: this.oldPassword })
        .type(InputType.Password)
        .height(44)
        .backgroundColor('#F1F5F9')
        .borderRadius(10)
        .onChange((v: string) => {
          this.oldPassword = v;
        })
      TextInput({ placeholder: '新密码（5-20位）', text: this.newPassword })
        .type(InputType.Password)
        .height(44)
        .backgroundColor('#F1F5F9')
        .borderRadius(10)
        .onChange((v: string) => {
          this.newPassword = v;
        })
      Button('确认修改')
        .type(ButtonType.Capsule)
        .backgroundColor(AppColors.PRIMARY)
        .fontColor('#FFFFFF')
        .width('100%')
        .height(44)
        .onClick(() => {
          this.submitPasswordChange();
        })
    }.padding(18).width('100%')
  }

  @Builder
  deactivateSheet() {
    Column({ space: 12 }) {
      Text('确认永久注销账号').fontSize(16).fontWeight(FontWeight.Bold).fontColor(AppColors.DANGER)
      Text('重要风险提示：注销一旦生效不可恢复，您的个人资料、相册与认证视频、全部聊天会话记录，以及账号内尚未到期的 VIP / SVIP 会员天数与当日剩余配额将立即永久清除且不予退还。请输入当前昵称确认：')
        .fontSize(12)
        .lineHeight(18)
        .fontColor(AppColors.SUBTLE)
      TextInput({ placeholder: '输入当前昵称确认', text: this.confirmNickname })
        .height(44)
        .backgroundColor('#F1F5F9')
        .borderRadius(10)
        .onChange((v: string) => {
          this.confirmNickname = v;
        })
      Button('确认永久注销')
        .type(ButtonType.Capsule)
        .backgroundColor(AppColors.DANGER)
        .fontColor('#FFFFFF')
        .width('100%')
        .height(44)
        .onClick(() => {
          this.submitDeactivate();
        })
    }.padding(18).width('100%')
  }

  @Builder
  serverSheet() {
    Column({ space: 12 }) {
      Text('后端 API 地址').fontSize(16).fontWeight(FontWeight.Bold)
      TextInput({ placeholder: 'http://10.72.121.3:8000', text: this.baseUrlInput })
        .height(44)
        .backgroundColor('#F1F5F9')
        .borderRadius(10)
        .onChange((v: string) => {
          this.baseUrlInput = v;
        })
      Button('保存配置')
        .type(ButtonType.Capsule)
        .backgroundColor(AppColors.PRIMARY)
        .fontColor('#FFFFFF')
        .width('100%')
        .height(44)
        .onClick(async () => {
          StorageService.setBaseUrl(this.baseUrlInput);
          await this.store.loadBootstrap();
          this.showServerSheet = false;
          UiUtils.toast(this.getUIContext(), '服务地址已更新');
        })
    }.padding(18).width('100%')
  }
}
