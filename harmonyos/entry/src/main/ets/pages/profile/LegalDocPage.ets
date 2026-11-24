import { AppColors } from '../../common/AppConfig';
import { TopNavBar } from '../../components/CommonWidgets';
import { AppStore } from '../../state/AppStore';

export class DocSection {
  heading: string = '';
  body: string = '';

  constructor(heading: string, body: string) {
    this.heading = heading;
    this.body = body;
  }
}

@ComponentV2
export struct LegalDocPage {
  @Param docType: string = 'privacy_policy';
  private store: AppStore = AppStore.shared();

  private pageTitle(): string {
    if (this.docType === 'user_agreement') {
      return '用户许可及服务协议';
    }
    if (this.docType === 'vip_agreement') {
      return 'VIP / SVIP 会员服务协议';
    }
    if (this.docType === 'info_checklist') {
      return '已收集个人信息清单';
    }
    if (this.docType === 'sdk_checklist') {
      return '第三方共享信息清单';
    }
    return '隐私保护政策';
  }

  private sections(): Array<DocSection> {
    if (this.docType === 'user_agreement') {
      return [
        new DocSection(
          '一、特别提示与成年人准入声明',
          '欢迎使用“觅聊”同城社交与线下生活邀约平台。本平台严格仅面向年满 18 周岁且具备完全民事行为能力的成年人提供服务。未满 18 周岁的未成年人严禁注册、登录或使用本应用；一经核实未成年人身份，平台将立即终止服务并清理相关账号数据。'
        ),
        new DocSection(
          '二、账号注册、真人核验与安全规范',
          '1. 您应使用本人合法持有的中国大陆手机号码完成注册，并妥善保管账号密码。\n2. 为保障真实交友环境，您可自愿发起真人活体认证、相册认证与视频认证；女性用户绑定微信号前须按平台风控规则完成真人认证。\n3. 账号仅限本人使用，同一时间仅允许单台设备在线（新设备登录将自动下线旧设备）。'
        ),
        new DocSection(
          '三、信息发布与社区行为底线',
          '用户在发布个人资料、生活动态、短视频、线下邀约及发送私信时，严禁制作、复制、发布或传播含有色情低俗、招嫖引流、电信网络诈骗、诱导站外投资/赌博/转账、虚假微信号欺诈、人身攻击及违法违规内容。平台配备实时敏感词过滤、人工巡检与一键举报拉黑机制，违规账号将被限制功能或永久封禁。'
        ),
        new DocSection(
          '四、线下邀约安全提示',
          '使用同城伴游、下午茶、看展等线下邀约功能时，请务必选择公共场所见面，注意人身与财产安全，切勿轻信任何金钱往来或代付请求。'
        ),
        new DocSection(
          '五、服务变更与账号注销',
          '您可随时通过“我的 -> 系统与隐私设置 -> 注销账号”自助申请永久注销账号。账号注销后，您的个人资料、互动记录及剩余会员权益将立即终止且无法恢复。'
        )
      ];
    }

    if (this.docType === 'vip_agreement') {
      return [
        new DocSection(
          '一、会员等级与每日配额叠加规则',
          '1. 觅聊提供普通 VIP 与超级 SVIP 两类会员服务，分别享有每日解锁微信号次数、主动发起私信搭讪人数、查看认证视频次数及专属特权（如高级筛选、完整来访记录、SVIP 隐身访问/隐藏距离/隐藏足迹）。\n2. 普通 VIP 与超级 SVIP 同时处于有效期内时，两档每日配额自动相加计算；每日 00:00（北京时间）重置当日额度，未使用额度不跨日累积。\n3. 对同一目标用户重复查看已解锁微信号或已建立会话继续聊天，永久免重复扣除配额。'
        ),
        new DocSection(
          '二、计费模式与有效期顺延说明（非自动续费）',
          '1. 本平台所有月度、季度、年度及永久会员套餐均为单次主动购买商品，不包含任何自动续费或静默代扣条款。\n2. 支付渠道以应用内展示为准（支持华为应用内支付 IAP Kit 等合规渠道）。重复购买相同等级按月套餐时，有效期将在原到期时间基础上顺延叠加。'
        ),
        new DocSection(
          '三、数字权益交付、掉单恢复与售后保障',
          '1. 会员服务属于数字化虚拟权益，开通核销成功后即时生效，除法律法规另有规定外不支持无理由退订；如遇网络波动导致未及时到账，可在会员中心点击“恢复历史购买”自动补单。\n2. 若您消耗配额解锁对方微信号后发现该微信号不存在或无法搜索添加，可通过举报工单上传截图或联系官方在线客服，核实属实后平台将退还当次解锁配额。'
        ),
        new DocSection(
          '四、违规封禁与主动注销处理',
          '若因违反《用户许可及服务协议》发布违法违规内容导致账号被封禁，或您主动申请永久注销账号，尚未使用的会员时长与配额视为自动放弃，不予折现或退还。'
        )
      ];
    }

    if (this.docType === 'info_checklist') {
      return [
        new DocSection(
          '1. 账号与身份核验信息',
          '• 收集字段：手机号码、加密登录密码、短信验证码。\n• 使用目的：完成账号注册、密码找回与唯一身份认证。\n• 收集场景：注册、登录、修改或重置密码时由用户主动输入。'
        ),
        new DocSection(
          '2. 社交名片与多媒体内容',
          '• 收集字段：头像、昵称、性别、出生日期（校验年满 18 周岁）、常驻城市、身高、职业、情感状态、个性签名、魅力标签、绑定微信号（加密掩码展示）、相册照片、认证视频、生活动态及线下邀约内容。\n• 使用目的：构建个人主页展示、同城发现推荐及微信号按配额解锁交换。'
        ),
        new DocSection(
          '3. 位置与网络属地信息',
          '• 收集字段：精确/大致经纬度坐标、解析城市名称、网络 IP 属地（省/直辖市）。\n• 使用目的：同城榜单推荐、卡片距离计算、动态/资料页法定 IP 属地展示及城市足迹记录（SVIP 可开启隐藏距离与隐藏足迹）。'
        ),
        new DocSection(
          '4. 设备与订单交易信息',
          '• 收集字段：应用内随机生成的设备实例标识（hm-UUID，非硬件不可变标识）、华为 Push Token、会员充值订单号、支付状态与配额使用流水。\n• 使用目的：保障单设备登录安全、离线私信推送及会员权益核销对账。'
        )
      ];
    }

    if (this.docType === 'sdk_checklist') {
      return [
        new DocSection(
          '1. 华为推送服务（@kit.PushKit）',
          '• 第三方主体：华为软件技术有限公司\n• 共享/收集信息：应用 Push Token、基础网络状态\n• 使用目的：在应用处于后台或离线时向用户推送新私信及系统通知\n• 隐私政策：参见华为开发者联盟官方隐私声明'
        ),
        new DocSection(
          '2. 华为位置服务（@kit.LocationKit）',
          '• 第三方主体：华为软件技术有限公司\n• 共享/收集信息：GNSS / 网络融合经纬度位置（仅在用户点击授权后调用）\n• 使用目的：获取当前所在城市并计算同城用户直线距离'
        ),
        new DocSection(
          '3. 华为视觉活体检测服务（@kit.VisionKit）',
          '• 第三方主体：华为软件技术有限公司\n• 共享/收集信息：前置摄像头实时动作检测画面帧\n• 使用目的：仅在用户主动发起“真人认证”时完成端侧活体核验，防止假照冒用'
        ),
        new DocSection(
          '4. 华为应用内支付服务（@kit.IAPKit）',
          '• 第三方主体：华为软件技术有限公司\n• 共享/收集信息：商品 ID、商户订单号、购买凭证（purchaseToken）\n• 使用目的：完成 VIP / SVIP 会员购买结算与未完成订单恢复'
        ),
        new DocSection(
          '5. 支付宝客户端支付通道（按运营开关启用）',
          '• 第三方主体：支付宝（中国）网络技术有限公司\n• 共享/收集信息：商户订单号、订单金额与支付结果回调\n• 使用目的：为用户提供备选会员订单支付结算服务'
        )
      ];
    }

    return [
      new DocSection(
        '更新与生效说明',
        '生效日期：2026 年 11 月 24 日\n应用名称：觅聊（HarmonyOS 原生版，包名 com.miliao.app）\n我们深知个人信息对您的重要性，在您点击同意本隐私政策前，应用不会发起任何网络请求，也不会初始化定位、推送或相机能力。'
      ),
      new DocSection(
        '一、我们如何按最小必要原则调用系统权限',
        '1. 位置权限（APPROXIMATELY_LOCATION / LOCATION）：仅在您登录进入主界面后按需申请，用于同城推荐与距离展示；拒绝授权不影响浏览推荐列表与收发私信。\n2. 相机权限（CAMERA）：仅在您主动进入“真人活体认证”页面时申请；相册选图与选视频均采用鸿蒙系统 PhotoViewPicker 安全控件，无需申请全局媒体库读取权限。\n3. 网络权限（INTERNET）：在您同意本政策后用于加载动态、收发消息与同步配置。'
      ),
      new DocSection(
        '二、信息存储、加密保护与去标识化',
        '您的账号数据存储于中华人民共和国境内服务器，密码经高强度单向哈希加盐存储，微信号默认掩码脱敏展示，仅在您绑定且对方通过平台配额合规解锁后可见。您可随时在设置中一键解绑微信号。'
      ),
      new DocSection(
        '三、您的个人信息权利（查询、撤回授权与注销）',
        '1. 查询与修改：可在“我的 -> 编辑”随时更新头像、昵称、签名与画像标签。\n2. 撤回隐私授权：可在“我的 -> 系统与隐私设置 -> 撤回隐私政策授权”随时撤回同意并退出登录。\n3. 永久注销账号：可在“我的 -> 系统与隐私设置 -> 注销账号”即时完成注销，平台将清除您的个人公开资料与会话连接。'
      ),
      new DocSection(
        '四、未成年人隐私保护与联系我们',
        '本应用严禁未满 18 周岁人员注册使用。如您对个人信息保护有任何疑问、申诉或举报，可通过应用内“消息 -> 官方在线客服”直接与我们联系，我们将在 15 个工作日内予以核实答复。'
      )
    ];
  }

  build() {
    NavDestination() {
      Column() {
        TopNavBar({
          title: this.pageTitle(),
          onBack: () => {
            this.store.pathStack.pop();
          }
        })

        Scroll() {
          Column({ space: 12 }) {
            if (this.docType === 'user_agreement' && this.store.bootstrap.userAgreementUrl.length > 0) {
              Text(`在线协议备案地址：${this.store.bootstrap.userAgreementUrl}`)
                .fontSize(11)
                .fontColor(AppColors.SUBTLE)
                .width('100%')
                .padding({ left: 4, right: 4 })
            } else if (this.docType === 'privacy_policy' && this.store.bootstrap.privacyPolicyUrl.length > 0) {
              Text(`在线政策备案地址：${this.store.bootstrap.privacyPolicyUrl}`)
                .fontSize(11)
                .fontColor(AppColors.SUBTLE)
                .width('100%')
                .padding({ left: 4, right: 4 })
            }

            ForEach(this.sections(), (sec: DocSection) => {
              Column({ space: 8 }) {
                Text(sec.heading)
                  .fontSize(15)
                  .fontWeight(FontWeight.Bold)
                  .fontColor(AppColors.INK)
                  .width('100%')
                Text(sec.body)
                  .fontSize(13)
                  .lineHeight(21)
                  .fontColor(AppColors.SUBTLE)
                  .width('100%')
              }
              .width('100%')
              .padding(16)
              .backgroundColor('#FFFFFF')
              .borderRadius(14)
            }, (sec: DocSection) => sec.heading)
          }
          .padding(14)
          .width('100%')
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
}
