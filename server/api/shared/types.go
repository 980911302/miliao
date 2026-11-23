package shared

import "encoding/json"

type Page struct {
	Page     int `json:"page" v:"min:1" dc:"页码"`
	PageSize int `json:"pageSize" v:"min:1|max:100" dc:"每页条数上限100"`
}
type ID struct {
	ID int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type UserCard struct {
	UserID             int64    `json:"userId" dc:"用户ID"`
	Avatar             string   `json:"avatar" dc:"头像地址"`
	Nickname           string   `json:"nickname" dc:"昵称"`
	Sex                string   `json:"sex" dc:"性别male或female"`
	Age                int      `json:"age" dc:"年龄"`
	HeightCM           int      `json:"heightCm" dc:"身高厘米"`
	City               string   `json:"city" dc:"所在城市"`
	IPRegion           string   `json:"ipRegion" dc:"IP属地"`
	Online             bool     `json:"online" dc:"是否在线"`
	LastActiveAt       int64    `json:"lastActiveAt" dc:"最后活跃秒时间戳"`
	DistanceKM         *float64 `json:"distanceKm" nullable:"true" dc:"距离公里为空时隐藏"`
	RealPersonVerified bool     `json:"realPersonVerified" dc:"真人认证"`
	AlbumVerified      bool     `json:"albumVerified" dc:"相册认证"`
	VideoVerified      bool     `json:"videoVerified" dc:"视频认证"`
	VIP                bool     `json:"vip" dc:"普通会员有效"`
	SVIP               bool     `json:"svip" dc:"超级会员有效"`
}
type Profile struct {
	UserCard
	Birthday       string     `json:"birthday" dc:"生日"`
	Province       string     `json:"province" dc:"省份"`
	Occupation     string     `json:"occupation" dc:"职业"`
	Relationship   string     `json:"relationship" dc:"情感状态"`
	Signature      string     `json:"signature" dc:"个性签名"`
	PortraitTags   []string   `json:"portraitTags" dc:"画像标签"`
	WechatMasked   string     `json:"wechatMasked" dc:"脱敏微信号"`
	Following      bool       `json:"following" dc:"是否关注"`
	Mutual         bool       `json:"mutual" dc:"是否互关"`
	FollowCount    int        `json:"followCount" dc:"关注数量"`
	FanCount       int        `json:"fanCount" dc:"粉丝数量"`
	LikeCount      int        `json:"likeCount" dc:"获赞数量"`
	Photos         []Photo    `json:"photos" dc:"相册"`
	Locations      []Location `json:"locations" dc:"地点足迹"`
	OnboardingStep int        `json:"onboardingStep" dc:"资料完善步骤"`
}
type Photo struct {
	ID          int64  `json:"id" dc:"照片ID"`
	URL         string `json:"url" dc:"图片地址"`
	FaceMatched bool   `json:"faceMatched" dc:"是否本人照片"`
}
type Video struct {
	ID        int64  `json:"id" dc:"视频ID"`
	UserID    int64  `json:"userId" dc:"作者ID"`
	CoverURL  string `json:"coverUrl" dc:"封面"`
	Status    string `json:"status" dc:"审核状态"`
	Reason    string `json:"reason" dc:"审核原因"`
	CreatedAt int64  `json:"createdAt" dc:"创建时间"`
}
type Location struct {
	City      string `json:"city" dc:"城市"`
	Address   string `json:"address" dc:"地址"`
	VisitedAt int64  `json:"visitedAt" dc:"到访时间"`
}
type Moment struct {
	ID        int64    `json:"id" dc:"动态ID"`
	Author    UserCard `json:"author" dc:"发布者"`
	Kind      string   `json:"kind" dc:"text或image或video"`
	Content   string   `json:"content" dc:"正文"`
	MediaURLs []string `json:"mediaUrls" dc:"媒体地址"`
	CoverURL  string   `json:"coverUrl" dc:"视频封面"`
	City      string   `json:"city" dc:"城市"`
	IPRegion  string   `json:"ipRegion" dc:"IP属地"`
	LikeCount int      `json:"likeCount" dc:"获赞数"`
	Liked     bool     `json:"liked" dc:"是否已点赞"`
	CreatedAt int64    `json:"createdAt" dc:"发布时间"`
}
type Invitation struct {
	ID              int64    `json:"id" dc:"邀约ID"`
	Author          UserCard `json:"author" dc:"发布者"`
	Scene           string   `json:"scene" dc:"travel或karaoke或tea或movie或game"`
	OriginCity      string   `json:"originCity" dc:"出发城市"`
	DestinationCity string   `json:"destinationCity" dc:"目的城市"`
	StartsOn        string   `json:"startsOn" dc:"出发日期"`
	EndsOn          string   `json:"endsOn" dc:"结束日期"`
	Plan            string   `json:"plan" dc:"活动计划"`
	POIName         string   `json:"poiName" dc:"活动地点"`
	Latitude        float64  `json:"latitude" dc:"纬度"`
	Longitude       float64  `json:"longitude" dc:"经度"`
	CreatedAt       int64    `json:"createdAt" dc:"发布时间"`
}
type Product struct {
	ID              int64  `json:"id" dc:"商品ID"`
	Tier            string `json:"tier" dc:"会员档位"`
	Name            string `json:"name" dc:"套餐名"`
	PriceFen        int64  `json:"priceFen" dc:"价格分"`
	Months          int    `json:"months" dc:"月数"`
	IsPermanent     bool   `json:"isPermanent" dc:"独立永久会员标识"`
	HuaweiProductID string `json:"huaweiProductId" dc:"华为商品ID"`
	Enabled         bool   `json:"enabled" dc:"上架状态"`
	PayQuantity     int64  `json:"payQuantity" dc:"独立销量统计"`
}
type TierConfig struct {
	Tier        string `json:"tier" dc:"档位"`
	WechatQuota int    `json:"wechatQuota" dc:"每日微信配额"`
	ChatQuota   int    `json:"chatQuota" dc:"每日聊天配额"`
	VideoQuota  int    `json:"videoQuota" dc:"每日视频配额"`
}
type Membership struct {
	Tier        string `json:"tier" dc:"档位"`
	ExpiresAt   *int64 `json:"expiresAt" nullable:"true" dc:"到期秒时间戳"`
	IsPermanent bool   `json:"isPermanent" dc:"是否永久"`
}
type Quota struct {
	WechatRemaining     int   `json:"wechatRemaining" dc:"微信剩余次数"`
	ChatRemaining       int   `json:"chatRemaining" dc:"聊天剩余人数"`
	VideoRemaining      int   `json:"videoRemaining" dc:"视频剩余次数"`
	FemaleChatRemaining int   `json:"femaleChatRemaining" dc:"女性免费聊天剩余次数"`
	ResetsAt            int64 `json:"resetsAt" dc:"下次自然日重置时间"`
}
type Order struct {
	OrderNo     string `json:"orderNo" dc:"业务订单号"`
	UserID      int64  `json:"userId" dc:"用户ID"`
	ProductID   int64  `json:"productId" dc:"商品ID"`
	Channel     string `json:"channel" dc:"支付渠道"`
	Status      string `json:"status" dc:"订单状态"`
	PriceFen    int64  `json:"priceFen" dc:"实付分"`
	Tier        string `json:"tier" dc:"档位"`
	Months      int    `json:"months" dc:"购买月数"`
	IsPermanent bool   `json:"isPermanent" dc:"永久权益快照"`
	CreatedAt   int64  `json:"createdAt" dc:"创建时间"`
	PaidAt      *int64 `json:"paidAt" nullable:"true" dc:"付款时间"`
}
type Conversation struct {
	Peer          UserCard `json:"peer" dc:"对方名片"`
	ConvID        string   `json:"convId" dc:"会话ID"`
	LastContent   string   `json:"lastContent" dc:"最新消息"`
	LastMessageAt int64    `json:"lastMessageAt" dc:"最新消息时间"`
	UnreadCount   int      `json:"unreadCount" dc:"未读数"`
}
type Message struct {
	ID         int64  `json:"id" dc:"消息ID"`
	ConvID     string `json:"convId" dc:"会话ID"`
	FromUserID int64  `json:"fromUserId" dc:"发送方"`
	ToUserID   int64  `json:"toUserId" dc:"接收方"`
	Content    string `json:"content" dc:"过滤后正文"`
	MsgType    string `json:"msgType" dc:"文本类型"`
	SentAt     int64  `json:"sentAt" dc:"发送时间"`
}
type News struct {
	ID        int64  `json:"id" dc:"资讯ID"`
	Title     string `json:"title" dc:"标题"`
	CoverURL  string `json:"coverUrl" dc:"封面"`
	Content   string `json:"content" dc:"富文本内容"`
	Published bool   `json:"published" dc:"是否发布"`
	CreatedAt int64  `json:"createdAt" dc:"发布时间"`
}
type Report struct {
	ID           int64    `json:"id" dc:"举报ID"`
	UserID       int64    `json:"userId" dc:"举报人"`
	TargetUserID int64    `json:"targetUserId" dc:"被举报人"`
	ResourceType string   `json:"resourceType" dc:"资源类型"`
	ResourceID   int64    `json:"resourceId" dc:"资源ID"`
	Content      string   `json:"content" dc:"举报描述"`
	EvidenceKeys []string `json:"evidenceKeys" dc:"证据对象键"`
	Status       string   `json:"status" dc:"处理状态"`
	Resolution   string   `json:"resolution" dc:"处理结论"`
}
type ConfigEntry struct {
	Key         string          `json:"key" dc:"配置键"`
	Value       json.RawMessage `json:"value" dc:"强类型JSON配置值"`
	Description string          `json:"description" dc:"中文说明"`
	Public      bool            `json:"public" dc:"是否可公开"`
	Revision    int64           `json:"revision" dc:"乐观锁版本"`
}
type AdminUser struct {
	ID       int64  `json:"id" dc:"管理员ID"`
	Username string `json:"username" dc:"登录名"`
	RoleID   int64  `json:"roleId" dc:"角色ID"`
	Status   string `json:"status" dc:"状态"`
}
type Role struct {
	ID          int64    `json:"id" dc:"角色ID"`
	Name        string   `json:"name" dc:"角色名"`
	Permissions []string `json:"permissions" dc:"权限为方法和路由模板"`
}
type UsageRecord struct {
	ID           int64  `json:"id" dc:"消耗记录ID"`
	UserID       int64  `json:"userId" dc:"用户ID"`
	TargetUserID int64  `json:"targetUserId" dc:"目标用户"`
	Action       string `json:"action" dc:"wechat或chat或video"`
	UsageDate    string `json:"usageDate" dc:"上海自然日"`
	Refunded     bool   `json:"refunded" dc:"是否退次"`
}
type Notification struct {
	ID        int64  `json:"id" dc:"通知ID"`
	Title     string `json:"title" dc:"标题"`
	Content   string `json:"content" dc:"内容"`
	Read      bool   `json:"read" dc:"已读状态"`
	CreatedAt int64  `json:"createdAt" dc:"时间"`
}
