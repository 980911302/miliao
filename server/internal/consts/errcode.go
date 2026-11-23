package consts

import "github.com/gogf/gf/v2/errors/gcode"

// 业务错误码统一注册表（严禁在 logic 中使用未注册魔数或裸 errors.New）。
var (
	// 0: 成功
	CodeOK = gcode.New(0, "ok", nil)

	// 10000–10099: 通用参数、鉴权与系统
	ErrNotImplemented      = gcode.New(10006, "接口契约已锁定，业务将在后续任务实现", nil)
	ErrProviderUnavailable = gcode.New(10007, "服务提供方未配置或暂不可用", nil)
	ErrConfigConflict      = gcode.New(11003, "配置已更新，请刷新后重试", nil)
	ErrInvalidParam        = gcode.New(10001, "请求参数不合法", nil)
	ErrUnauthorized        = gcode.New(10002, "未登录或登录已过期", nil)
	ErrForbidden           = gcode.New(10003, "无权执行此操作", nil)
	ErrNotFound            = gcode.New(10004, "目标资源不存在", nil)
	ErrTooManyRequests     = gcode.New(10005, "操作过于频繁，请稍后再试", nil)
	ErrInternal            = gcode.New(10099, "系统繁忙，请稍后重试", nil)

	// 10100–10199: 账号登录、短信与设备风控
	ErrSmsCodeInvalid       = gcode.New(10101, "短信验证码错误或已过期", nil)
	ErrInvalidCredentials   = gcode.New(10102, "账号或密码错误", nil)
	ErrDeviceBanned         = gcode.New(10103, "当前设备已被限制使用", nil)
	ErrAccountDisabled      = gcode.New(10104, "账号已被停用或封禁", nil)
	ErrAccountAlreadyExists = gcode.New(10105, "该手机号已注册", nil)
	ErrNicknameMismatch     = gcode.New(10106, "输入的昵称与当前账号不一致", nil)
	ErrProfileIncomplete    = gcode.New(10107, "请先完善基础资料", nil)

	// 10200–10299: 个人资料、绑定微信与三项认证
	ErrRealPersonRequiredForWechat = gcode.New(10201, "女性用户需先完成真人认证后才能绑定微信号", nil)
	ErrFaceNotDetected             = gcode.New(10202, "未检测到清晰正面人脸，请重新上传头像", nil)
	ErrFaceMatchFailed             = gcode.New(10203, "活体照与头像相似度未达要求", nil)
	ErrImageUnsafe                 = gcode.New(10204, "图片内容不符合安全规范", nil)
	ErrAlbumLimitExceeded          = gcode.New(10205, "相册图片数量超出上限", nil)
	ErrVideoSizeExceeded           = gcode.New(10206, "视频文件体积超过平台限制", nil)

	// 10300–10399: 定位、足迹、IP 属地与同性详情隔离
	ErrSameSexDetailForbidden = gcode.New(10301, "该用户信息不可查看", nil)
	ErrLocationParseFailed    = gcode.New(10302, "定位地址解析失败", nil)

	// 10400–10499: 找人列表、高级筛选与来访记录
	ErrFilterVipRequired  = gcode.New(10401, "高级筛选为会员专属特权，请开通会员", nil)
	ErrVisitorVipRequired = gcode.New(10402, "查看完整来访记录需开通会员", nil)

	// 10500–10599: 动态广场与个人资源归属
	ErrDynamicVipRequired = gcode.New(10501, "发布动态为会员专属权益，请开通会员", nil)
	ErrNotResourceOwner   = gcode.New(10502, "仅允许操作本人创建的资源", nil)
	ErrMomentNotFound     = gcode.New(10503, "动态不存在或已删除", nil)

	// 10600–10699: 线下活动邀约
	ErrInvitationNotFound = gcode.New(10601, "活动邀约不存在或已删除", nil)

	// 10700–10799: VIP / SVIP 权益与每日配额
	ErrVipRequired        = gcode.New(10701, "该功能需开通会员后使用", nil)
	ErrSvipRequired       = gcode.New(10702, "该隐私特权仅超级会员（SVIP）可用", nil)
	ErrDailyQuotaExceeded = gcode.New(10703, "今日可用次数已用完，升级或续费可增加额度", nil)

	// 10800–10899: 支付与订单幂等
	ErrPaymentVerifyFailed   = gcode.New(10801, "支付凭证校验失败", nil)
	ErrOrderAlreadyProcessed = gcode.New(10802, "该交易流水已完成核销，请勿重复提交", nil)
	ErrChannelDisabled       = gcode.New(10803, "当前支付渠道暂未开启", nil)
	ErrProductNotFound       = gcode.New(10804, "会员套餐商品不存在或已下架", nil)

	// 10900–10999: WebSocket IM 与黑名单
	ErrBlockedByPeer = gcode.New(10901, "已被对方拉黑，无法发送消息", nil)
	ErrInBlacklist   = gcode.New(10902, "你已拉黑对方，请先移出小黑屋", nil)

	// 11000–11099: 管理后台 RBAC 与热更新开关
	ErrAdminForbidden    = gcode.New(11001, "需要管理员权限且禁止使用 App Token 访问", nil)
	ErrConfigKeyNotFound = gcode.New(11002, "配置项不存在", nil)
)
