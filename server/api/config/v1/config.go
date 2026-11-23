package v1

import "github.com/gogf/gf/v2/frame/g"

type BootstrapReq struct {
	g.Meta `path:"/app/v1/public/bootstrap" method:"get" tags:"Config" summary:"获取客户端全局热更新开关与字典配置"`
}

type FeatureSwitches struct {
	VxAuthority      bool `json:"vxAuthority" dc:"解锁微信会员开关"`
	ChatAuthority    bool `json:"chatAuthority" dc:"发起聊天会员开关"`
	VideoAuthority   bool `json:"videoAuthority" dc:"查看视频会员开关"`
	DynamicAuthority bool `json:"dynamicAuthority" dc:"发朋友圈动态会员开关"`
	FilterAuthority  bool `json:"filterAuthority" dc:"高级筛选会员开关"`
	VisitorAuthority bool `json:"visitorAuthority" dc:"来访记录会员开关"`
	HarmonyAliPay    bool `json:"harmonyAliPay" dc:"是否切流至支付宝（false 走华为 IAP）"`
}

type BootstrapRes struct {
	ICP                   string          `json:"icp" dc:"ICP备案号"`
	PayChannel            string          `json:"payChannel" dc:"当前支付渠道"`
	CustomerServiceUserID int64           `json:"customerServiceUserId" dc:"官方客服用户ID"`
	Switches              FeatureSwitches `json:"switches" dc:"动态运营与过审模式开关"`
	LatestVersion         string          `json:"latestVersion" dc:"最新客户端版本号"`
	Notice                string          `json:"notice" dc:"消息页顶部公告"`
	VideoMaxMB            int             `json:"videoMaxMb" dc:"视频上传体积上限（MB）"`
	PortraitTags          []string        `json:"portraitTags" dc:"自我画像可选标签"`
	Occupations           []string        `json:"occupations" dc:"职业选项列表"`
	UserAgreement         string          `json:"userAgreementUrl" dc:"用户协议链接"`
	PrivacyPolicy         string          `json:"privacyPolicyUrl" dc:"隐私协议链接"`
}
