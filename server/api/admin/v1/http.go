package v1

import (
	"encoding/json"
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type LoginReq struct {
	g.Meta   `path:"/admin/v1/public/login" method:"post" tags:"Admin" summary:"管理员登录独立签名密钥"`
	Username string `json:"username" v:"required|max-length:64" dc:"管理员账号"`
	Password string `json:"password" format:"password" v:"required|max-length:128" dc:"管理员密码"`
}
type LoginRes struct {
	Token       string   `json:"token" dc:"管理员令牌"`
	ExpiresAt   int64    `json:"expiresAt" dc:"到期时间"`
	Permissions []string `json:"permissions" dc:"权限清单"`
}
type MeReq struct {
	g.Meta `path:"/admin/v1/me" method:"get" tags:"Admin" summary:"当前管理员身份权限" security:"AdminJWT"`
}
type MeRes struct {
	Admin       shared.AdminUser `json:"admin" dc:"管理员"`
	Permissions []string         `json:"permissions" dc:"权限"`
}
type LogoutReq struct {
	g.Meta `path:"/admin/v1/logout" method:"post" tags:"Admin" summary:"管理员退出撤销令牌" security:"AdminJWT"`
}
type LogoutRes struct {
}
type DashboardReq struct {
	g.Meta `path:"/admin/v1/dashboard" method:"get" tags:"Admin" summary:"经营指标与最近登录注册充值" security:"AdminJWT"`
}
type DashboardRes struct {
	RechargeFen         int64             `json:"rechargeFen" dc:"总充值分"`
	RegisteredCount     int64             `json:"registeredCount" dc:"注册人数"`
	ARPUFen             float64           `json:"arpuFen" dc:"单注册价值分"`
	OnlineCount         int64             `json:"onlineCount" dc:"在线人数"`
	RecentLogins        []shared.UserCard `json:"recentLogins" dc:"最近登录"`
	RecentRegistrations []shared.UserCard `json:"recentRegistrations" dc:"最近注册"`
	RecentOrders        []shared.Order    `json:"recentOrders" dc:"最近充值"`
}
type UsersReq struct {
	g.Meta         `path:"/admin/v1/users" method:"get" tags:"Admin" summary:"用户风控列表" security:"AdminJWT"`
	UserID         int64  `json:"userId" v:"min:1" dc:"用户ID"`
	Phone          string `json:"phone" dc:"手机号"`
	Nickname       string `json:"nickname" dc:"昵称"`
	Status         string `json:"status" v:"in:active,disabled,deleted" dc:"状态"`
	RegisteredFrom string `json:"registeredFrom" dc:"注册开始时间"`
	RegisteredTo   string `json:"registeredTo" dc:"注册结束时间"`
	shared.Page
}
type UsersRes struct {
	Items []AdminAppUser `json:"items" dc:"分页数据"`
	Total int            `json:"total" dc:"总数"`
}
type UserDetailReq struct {
	g.Meta `path:"/admin/v1/users/{userId}" method:"get" tags:"Admin" summary:"用户详情包含相册" security:"AdminJWT"`
	UserID int64 `json:"userId" v:"required|min:1" dc:"目标用户ID"`
}
type UserDetailRes struct {
	Profile shared.Profile `json:"profile" dc:"完整资料"`
	Phone   string         `json:"phone" dc:"手机号"`
	Status  string         `json:"status" dc:"状态"`
	LastIP  string         `json:"lastIp" dc:"最近登录IP"`
	Devices []string       `json:"devices" dc:"关联设备"`
}
type DisableUserReq struct {
	g.Meta `path:"/admin/v1/users/{userId}/disable" method:"post" tags:"Admin" summary:"停用联动封设备与强制下线" security:"AdminJWT"`
	UserID int64  `json:"userId" v:"required|min:1" dc:"目标用户ID"`
	Reason string `json:"reason" v:"required|max-length:500" dc:"封禁原因"`
}
type DisableUserRes struct {
}
type EnableUserReq struct {
	g.Meta `path:"/admin/v1/users/{userId}/enable" method:"post" tags:"Admin" summary:"启用账号设备需单独解封" security:"AdminJWT"`
	UserID int64 `json:"userId" v:"required|min:1" dc:"目标用户ID"`
}
type EnableUserRes struct {
}
type UserVerificationReq struct {
	g.Meta     `path:"/admin/v1/users/{userId}/verifications" method:"put" tags:"Admin" summary:"人工调整三项认证" security:"AdminJWT"`
	UserID     int64  `json:"userId" v:"required|min:1" dc:"目标用户ID"`
	RealPerson bool   `json:"realPerson" dc:"真人认证"`
	Album      bool   `json:"album" dc:"相册认证"`
	Video      bool   `json:"video" dc:"视频认证"`
	Reason     string `json:"reason" v:"required|max-length:500" dc:"操作原因"`
}
type UserVerificationRes struct {
}
type UserMembershipReq struct {
	g.Meta      `path:"/admin/v1/users/{userId}/membership" method:"put" tags:"Admin" summary:"人工调整双档会员期限" security:"AdminJWT"`
	UserID      int64  `json:"userId" v:"required|min:1" dc:"目标用户ID"`
	Tier        string `json:"tier" v:"required|in:vip,svip" dc:"会员档位"`
	ExpiresAt   int64  `json:"expiresAt" v:"min:1" dc:"到期秒时间戳"`
	IsPermanent bool   `json:"isPermanent" dc:"永久权益"`
	Reason      string `json:"reason" v:"required|max-length:500" dc:"操作原因"`
}
type UserMembershipRes struct {
}
type UnbindWechatReq struct {
	g.Meta `path:"/admin/v1/users/{userId}/wechat" method:"delete" tags:"Admin" summary:"强制解绑他人微信" security:"AdminJWT"`
	UserID int64  `json:"userId" v:"required|min:1" dc:"目标用户ID"`
	Reason string `json:"reason" v:"required|max-length:500" dc:"操作原因"`
}
type UnbindWechatRes struct {
}
type ProductsReq struct {
	g.Meta `path:"/admin/v1/vip/products" method:"get" tags:"Admin" summary:"管理会员商品" security:"AdminJWT"`
	shared.Page
}
type ProductsRes struct {
	Items []shared.Product `json:"items" dc:"分页数据"`
	Total int              `json:"total" dc:"总数"`
}
type CreateProductReq struct {
	g.Meta          `path:"/admin/v1/vip/products" method:"post" tags:"Admin" summary:"新建会员套餐" security:"AdminJWT"`
	Tier            string `json:"tier" v:"required|in:vip,svip" dc:"档位"`
	Name            string `json:"name" v:"required|max-length:100" dc:"套餐名"`
	PriceFen        int64  `json:"priceFen" v:"required|min:1" dc:"价格分"`
	Months          int    `json:"months" v:"min:0|max:1200" dc:"月数"`
	IsPermanent     bool   `json:"isPermanent" dc:"独立永久会员标识"`
	HuaweiProductID string `json:"huaweiProductId" v:"required|max-length:200" dc:"华为商品ID"`
	Enabled         bool   `json:"enabled" dc:"上架状态"`
}
type CreateProductRes struct {
	ID int64 `json:"id" dc:"商品ID"`
}
type UpdateProductReq struct {
	g.Meta          `path:"/admin/v1/vip/products/{id}" method:"put" tags:"Admin" summary:"修改套餐永久标识与销量独立" security:"AdminJWT"`
	ID              int64  `json:"id" v:"required|min:1" dc:"资源ID"`
	Tier            string `json:"tier" v:"required|in:vip,svip" dc:"档位"`
	Name            string `json:"name" v:"required|max-length:100" dc:"套餐名"`
	PriceFen        int64  `json:"priceFen" v:"required|min:1" dc:"价格分"`
	Months          int    `json:"months" v:"min:0|max:1200" dc:"月数"`
	IsPermanent     bool   `json:"isPermanent" dc:"独立永久会员标识"`
	HuaweiProductID string `json:"huaweiProductId" v:"required|max-length:200" dc:"华为商品ID"`
	Enabled         bool   `json:"enabled" dc:"上架状态"`
}
type UpdateProductRes struct {
}
type TierConfigsReq struct {
	g.Meta `path:"/admin/v1/vip/tiers" method:"get" tags:"Admin" summary:"独立档位权益配置" security:"AdminJWT"`
}
type TierConfigsRes struct {
	Items []shared.TierConfig `json:"items" dc:"档位配置"`
}
type UpdateTierReq struct {
	g.Meta      `path:"/admin/v1/vip/tiers/{tier}" method:"put" tags:"Admin" summary:"修改档位每日权益" security:"AdminJWT"`
	Tier        string `json:"tier" v:"required|in:vip,svip" dc:"档位"`
	WechatQuota int    `json:"wechatQuota" v:"min:0|max:100000" dc:"微信配额"`
	ChatQuota   int    `json:"chatQuota" v:"min:0|max:100000" dc:"聊天配额"`
	VideoQuota  int    `json:"videoQuota" v:"min:0|max:100000" dc:"视频配额"`
}
type UpdateTierRes struct {
}
type OrdersReq struct {
	g.Meta  `path:"/admin/v1/orders" method:"get" tags:"Admin" summary:"支付订单筛选" security:"AdminJWT"`
	UserID  int64  `json:"userId" v:"min:1" dc:"用户ID"`
	OrderNo string `json:"orderNo" dc:"订单号"`
	Channel string `json:"channel" v:"in:huawei_iap,alipay" dc:"渠道"`
	Status  string `json:"status" v:"in:pending,paid,closed,refunded" dc:"状态"`
	shared.Page
}
type OrdersRes struct {
	Items []shared.Order `json:"items" dc:"分页数据"`
	Total int            `json:"total" dc:"总数"`
}
type ExportOrdersReq struct {
	g.Meta  `path:"/admin/v1/orders/export" method:"get" tags:"Admin" summary:"导出订单下载地址" security:"AdminJWT"`
	UserID  int64  `json:"userId" v:"min:1" dc:"用户ID"`
	OrderNo string `json:"orderNo" dc:"订单号"`
	Channel string `json:"channel" v:"in:huawei_iap,alipay" dc:"渠道"`
	Status  string `json:"status" v:"in:pending,paid,closed,refunded" dc:"状态"`
	shared.Page
}
type ExportOrdersRes struct {
	DownloadURL string `json:"downloadUrl" dc:"临时下载地址"`
	ExpiresAt   int64  `json:"expiresAt" dc:"有效期"`
}
type UsageReq struct {
	g.Meta    `path:"/admin/v1/vip/usage" method:"get" tags:"Admin" summary:"每日消耗与互动记录" security:"AdminJWT"`
	UserID    int64  `json:"userId" v:"min:1" dc:"用户ID"`
	UsageDate string `json:"usageDate" v:"date" dc:"自然日"`
	Action    string `json:"action" v:"in:wechat,chat,video" dc:"动作"`
	shared.Page
}
type UsageRes struct {
	Items []shared.UsageRecord `json:"items" dc:"分页数据"`
	Total int                  `json:"total" dc:"总数"`
}
type RefundUsageReq struct {
	g.Meta `path:"/admin/v1/vip/usage/{id}/refund" method:"post" tags:"Admin" summary:"客服核实后当日幂等退次数" security:"AdminJWT"`
	ID     int64  `json:"id" v:"required|min:1" dc:"资源ID"`
	Reason string `json:"reason" v:"required|max-length:500" dc:"售后原因"`
}
type RefundUsageRes struct {
}
type GrantQuotaReq struct {
	g.Meta `path:"/admin/v1/vip/quota/grant" method:"post" tags:"Admin" summary:"客服补发当日配额" security:"AdminJWT"`
	UserID int64  `json:"userId" v:"required|min:1" dc:"目标用户ID"`
	Action string `json:"action" v:"required|in:wechat,chat,video" dc:"动作"`
	Count  int    `json:"count" v:"required|min:1|max:1000" dc:"补发次数"`
	Reason string `json:"reason" v:"required|max-length:500" dc:"原因"`
}
type GrantQuotaRes struct {
}
type VideosReq struct {
	g.Meta `path:"/admin/v1/videos" method:"get" tags:"Admin" summary:"用户视频人工审核列表" security:"AdminJWT"`
	UserID int64  `json:"userId" v:"min:1" dc:"用户ID"`
	Status string `json:"status" v:"in:pending,approved,rejected" dc:"审核状态"`
	shared.Page
}
type VideosRes struct {
	Items []shared.Video `json:"items" dc:"分页数据"`
	Total int            `json:"total" dc:"总数"`
}
type ReviewVideoReq struct {
	g.Meta `path:"/admin/v1/videos/{id}/review" method:"put" tags:"Admin" summary:"人工审核视频联动认证" security:"AdminJWT"`
	ID     int64  `json:"id" v:"required|min:1" dc:"资源ID"`
	Status string `json:"status" v:"required|in:approved,rejected" dc:"审核结果"`
	Reason string `json:"reason" v:"max-length:500" dc:"审核原因"`
}
type ReviewVideoRes struct {
}
type MomentsReq struct {
	g.Meta  `path:"/admin/v1/moments" method:"get" tags:"Admin" summary:"动态巡检" security:"AdminJWT"`
	UserID  int64  `json:"userId" v:"min:1" dc:"用户ID"`
	Keyword string `json:"keyword" dc:"内容检索"`
	City    string `json:"city" dc:"城市"`
	shared.Page
}
type MomentsRes struct {
	Items []shared.Moment `json:"items" dc:"分页数据"`
	Total int             `json:"total" dc:"总数"`
}
type RemoveMomentsReq struct {
	g.Meta `path:"/admin/v1/moments/{id}" method:"delete" tags:"Admin" summary:"下架违规动态" security:"AdminJWT"`
	ID     int64  `json:"id" v:"required|min:1" dc:"资源ID"`
	Reason string `json:"reason" v:"required|max-length:500" dc:"下架原因"`
}
type RemoveMomentsRes struct {
}
type InvitationsReq struct {
	g.Meta  `path:"/admin/v1/invitations" method:"get" tags:"Admin" summary:"邀约巡检" security:"AdminJWT"`
	UserID  int64  `json:"userId" v:"min:1" dc:"用户ID"`
	Keyword string `json:"keyword" dc:"内容检索"`
	City    string `json:"city" dc:"城市"`
	shared.Page
}
type InvitationsRes struct {
	Items []shared.Invitation `json:"items" dc:"分页数据"`
	Total int                 `json:"total" dc:"总数"`
}
type RemoveInvitationsReq struct {
	g.Meta `path:"/admin/v1/invitations/{id}" method:"delete" tags:"Admin" summary:"下架违规邀约" security:"AdminJWT"`
	ID     int64  `json:"id" v:"required|min:1" dc:"资源ID"`
	Reason string `json:"reason" v:"required|max-length:500" dc:"下架原因"`
}
type RemoveInvitationsRes struct {
}
type MessagesReq struct {
	g.Meta     `path:"/admin/v1/im/messages" method:"get" tags:"Admin" summary:"全站聊天流水审计" security:"AdminJWT"`
	FromUserID int64  `json:"fromUserId" v:"min:1" dc:"发送者"`
	ToUserID   int64  `json:"toUserId" v:"min:1" dc:"接收者"`
	MsgType    string `json:"msgType" v:"in:text" dc:"消息类型"`
	FromTime   int64  `json:"fromTime" dc:"开始秒时间戳"`
	ToTime     int64  `json:"toTime" dc:"结束秒时间戳"`
	shared.Page
}
type MessagesRes struct {
	Items []shared.Message `json:"items" dc:"分页数据"`
	Total int              `json:"total" dc:"总数"`
}
type ReportsReq struct {
	g.Meta `path:"/admin/v1/reports" method:"get" tags:"Admin" summary:"举报投诉工单" security:"AdminJWT"`
	Status string `json:"status" v:"in:pending,handled,rejected" dc:"状态"`
	shared.Page
}
type ReportsRes struct {
	Items []shared.Report `json:"items" dc:"分页数据"`
	Total int             `json:"total" dc:"总数"`
}
type ResolveReportReq struct {
	g.Meta     `path:"/admin/v1/reports/{id}" method:"put" tags:"Admin" summary:"处理投诉" security:"AdminJWT"`
	ID         int64  `json:"id" v:"required|min:1" dc:"资源ID"`
	Status     string `json:"status" v:"required|in:handled,rejected" dc:"状态"`
	Resolution string `json:"resolution" v:"required|max-length:2000" dc:"处理结论"`
}
type ResolveReportRes struct {
}
type BannedDevicesReq struct {
	g.Meta `path:"/admin/v1/banned-devices" method:"get" tags:"Admin" summary:"封禁设备列表" security:"AdminJWT"`
	shared.Page
}
type BannedDevicesRes struct {
	Items []BannedDevice `json:"items" dc:"分页数据"`
	Total int            `json:"total" dc:"总数"`
}
type UnbanDeviceReq struct {
	g.Meta   `path:"/admin/v1/banned-devices/{deviceId}" method:"delete" tags:"Admin" summary:"解封设备" security:"AdminJWT"`
	DeviceID string `json:"deviceId" v:"required|max-length:128" dc:"设备码"`
}
type UnbanDeviceRes struct {
}
type NewsReq struct {
	g.Meta `path:"/admin/v1/tourism/news" method:"get" tags:"Admin" summary:"旅游资讯管理" security:"AdminJWT"`
	shared.Page
}
type NewsRes struct {
	Items []shared.News `json:"items" dc:"分页数据"`
	Total int           `json:"total" dc:"总数"`
}
type CreateNewsReq struct {
	g.Meta    `path:"/admin/v1/tourism/news" method:"post" tags:"Admin" summary:"发布旅游资讯" security:"AdminJWT"`
	Title     string `json:"title" v:"required|max-length:200" dc:"标题"`
	CoverKey  string `json:"coverKey" v:"max-length:512" dc:"封面对象键"`
	Content   string `json:"content" v:"required|max-length:100000" dc:"富文本内容"`
	Published bool   `json:"published" dc:"上下架"`
}
type CreateNewsRes struct {
	ID int64 `json:"id" dc:"资讯ID"`
}
type UpdateNewsReq struct {
	g.Meta    `path:"/admin/v1/tourism/news/{id}" method:"put" tags:"Admin" summary:"编辑上下架资讯" security:"AdminJWT"`
	ID        int64  `json:"id" v:"required|min:1" dc:"资源ID"`
	Title     string `json:"title" v:"required|max-length:200" dc:"标题"`
	CoverKey  string `json:"coverKey" v:"max-length:512" dc:"封面对象键"`
	Content   string `json:"content" v:"required|max-length:100000" dc:"富文本内容"`
	Published bool   `json:"published" dc:"上下架"`
}
type UpdateNewsRes struct {
}
type DeleteNewsReq struct {
	g.Meta `path:"/admin/v1/tourism/news/{id}" method:"delete" tags:"Admin" summary:"删除资讯" security:"AdminJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type DeleteNewsRes struct {
}
type ConfigsReq struct {
	g.Meta `path:"/admin/v1/configs" method:"get" tags:"Admin" summary:"全部热更新开关与字典" security:"AdminJWT"`
}
type ConfigsRes struct {
	Items []shared.ConfigEntry `json:"items" dc:"配置项"`
}
type UpdateConfigReq struct {
	g.Meta   `path:"/admin/v1/configs/{key}" method:"put" tags:"Admin" summary:"热更新配置并原子校验版本" security:"AdminJWT"`
	Key      string          `json:"key" v:"required|max-length:128" dc:"配置键"`
	Value    json.RawMessage `json:"value" v:"required" dc:"配置JSON值"`
	Revision int64           `json:"revision" v:"required|min:1" dc:"当前配置版本"`
}
type UpdateConfigRes struct {
	Entry shared.ConfigEntry `json:"entry" dc:"更新后配置"`
}
type AdminsReq struct {
	g.Meta `path:"/admin/v1/admins" method:"get" tags:"Admin" summary:"独立管理员列表" security:"AdminJWT"`
	shared.Page
}
type AdminsRes struct {
	Items []shared.AdminUser `json:"items" dc:"分页数据"`
	Total int                `json:"total" dc:"总数"`
}
type CreateAdminReq struct {
	g.Meta   `path:"/admin/v1/admins" method:"post" tags:"Admin" summary:"创建管理员" security:"AdminJWT"`
	Username string `json:"username" v:"required|length:3,64" dc:"账号"`
	Password string `json:"password" format:"password" v:"required|length:10,128" dc:"密码"`
	RoleID   int64  `json:"roleId" v:"required|min:1" dc:"角色ID"`
}
type CreateAdminRes struct {
	ID int64 `json:"id" dc:"管理员ID"`
}
type UpdateAdminReq struct {
	g.Meta `path:"/admin/v1/admins/{id}" method:"put" tags:"Admin" summary:"调整管理员角色状态" security:"AdminJWT"`
	ID     int64  `json:"id" v:"required|min:1" dc:"资源ID"`
	RoleID int64  `json:"roleId" v:"required|min:1" dc:"角色ID"`
	Status string `json:"status" v:"required|in:active,disabled" dc:"状态"`
}
type UpdateAdminRes struct {
}
type RolesReq struct {
	g.Meta `path:"/admin/v1/roles" method:"get" tags:"Admin" summary:"RBAC角色列表" security:"AdminJWT"`
}
type RolesRes struct {
	Items []shared.Role `json:"items" dc:"角色"`
}
type CreateRoleReq struct {
	g.Meta      `path:"/admin/v1/roles" method:"post" tags:"Admin" summary:"创建权限角色" security:"AdminJWT"`
	Name        string   `json:"name" v:"required|length:1,64" dc:"角色名"`
	Permissions []string `json:"permissions" v:"required|length:1,200" dc:"权限清单"`
}
type CreateRoleRes struct {
	ID int64 `json:"id" dc:"角色ID"`
}
type UpdateRoleReq struct {
	g.Meta      `path:"/admin/v1/roles/{id}" method:"put" tags:"Admin" summary:"更新RBAC权限即时生效" security:"AdminJWT"`
	ID          int64    `json:"id" v:"required|min:1" dc:"资源ID"`
	Name        string   `json:"name" v:"required|length:1,64" dc:"角色名"`
	Permissions []string `json:"permissions" v:"required|length:1,200" dc:"权限清单"`
}
type UpdateRoleRes struct {
}
type AdminAppUser struct {
	Profile      shared.Profile `json:"profile" dc:"用户资料"`
	Phone        string         `json:"phone" dc:"手机号"`
	Status       string         `json:"status" dc:"账号状态"`
	RegisteredAt int64          `json:"registeredAt" dc:"注册时间"`
}
type BannedDevice struct {
	DeviceID  string `json:"deviceId" dc:"设备码"`
	Reason    string `json:"reason" dc:"原因"`
	CreatedAt int64  `json:"createdAt" dc:"封禁时间"`
}
