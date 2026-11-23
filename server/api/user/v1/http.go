package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type OnboardBasicReq struct {
	g.Meta    `path:"/app/v1/user/onboarding/basic" method:"put" tags:"User" summary:"注册基础资料" security:"AppJWT"`
	AvatarKey string `json:"avatarKey" v:"required|max-length:512" dc:"头像对象键"`
	Nickname  string `json:"nickname" v:"required|length:1,6" dc:"昵称"`
	Birthday  string `json:"birthday" v:"required|date" dc:"生日"`
	Province  string `json:"province" v:"required|max-length:64" dc:"省份"`
	City      string `json:"city" v:"required|max-length:64" dc:"常驻城市"`
	Sex       string `json:"sex" v:"required|in:male,female" dc:"注册性别不可自行修改"`
}
type OnboardBasicRes struct {
}
type OnboardCharmReq struct {
	g.Meta       `path:"/app/v1/user/onboarding/charm" method:"put" tags:"User" summary:"完善画像标签签名" security:"AppJWT"`
	PortraitTags []string `json:"portraitTags" v:"length:0,10" dc:"最多十个画像标签"`
	Signature    string   `json:"signature" v:"max-length:200" dc:"个性签名"`
}
type OnboardCharmRes struct {
}
type MeReq struct {
	g.Meta `path:"/app/v1/user/me" method:"get" tags:"User" summary:"我的完整资料" security:"AppJWT"`
}
type MeRes struct {
	Profile shared.Profile `json:"profile" dc:"个人资料"`
}
type UpdateProfileReq struct {
	g.Meta       `path:"/app/v1/user/me" method:"put" tags:"User" summary:"编辑本人资料" security:"AppJWT"`
	AvatarKey    string   `json:"avatarKey" v:"required|max-length:512" dc:"头像对象键"`
	Nickname     string   `json:"nickname" v:"required|length:1,6" dc:"昵称"`
	Birthday     string   `json:"birthday" v:"required|date" dc:"生日"`
	Province     string   `json:"province" v:"required|max-length:64" dc:"省份"`
	City         string   `json:"city" v:"required|max-length:64" dc:"常驻城市"`
	HeightCM     int      `json:"heightCm" v:"min:100|max:250" dc:"身高"`
	Occupation   string   `json:"occupation" v:"max-length:64" dc:"职业"`
	Relationship string   `json:"relationship" v:"in:single,secret" dc:"情感状态"`
	Signature    string   `json:"signature" v:"max-length:200" dc:"签名"`
	PortraitTags []string `json:"portraitTags" v:"length:0,10" dc:"画像标签"`
}
type UpdateProfileRes struct {
}
type DetailReq struct {
	g.Meta `path:"/app/v1/users/{userId}" method:"get" tags:"User" summary:"查看主页并记录访问" security:"AppJWT"`
	UserID int64 `json:"userId" v:"required|min:1" dc:"目标用户ID"`
}
type DetailRes struct {
	Profile shared.Profile `json:"profile" dc:"用户资料"`
}
type BindWechatReq struct {
	g.Meta `path:"/app/v1/user/wechat" method:"put" tags:"User" summary:"绑定微信女性需真人认证" security:"AppJWT"`
	Wechat string `json:"wechat" v:"required|length:6,32" dc:"微信号"`
}
type BindWechatRes struct {
}
type UnbindWechatReq struct {
	g.Meta `path:"/app/v1/user/wechat" method:"delete" tags:"User" summary:"解绑本人微信" security:"AppJWT"`
}
type UnbindWechatRes struct {
}
type UnlockWechatReq struct {
	g.Meta `path:"/app/v1/users/{userId}/wechat/unlock" method:"post" tags:"User" summary:"确认消耗配额解锁微信重复不扣次" security:"AppJWT"`
	UserID int64 `json:"userId" v:"required|min:1" dc:"目标用户ID"`
}
type UnlockWechatRes struct {
	Wechat       string `json:"wechat" dc:"明文微信"`
	Consumed     bool   `json:"consumed" dc:"本次是否扣次"`
	Remaining    int    `json:"remaining" dc:"剩余次数"`
	AfterSaleTip string `json:"afterSaleTip" dc:"加好友备注及投诉退次提示"`
}
type PhotosReq struct {
	g.Meta `path:"/app/v1/user/photos" method:"get" tags:"User" summary:"我的相册" security:"AppJWT"`
}
type PhotosRes struct {
	Items []shared.Photo `json:"items" dc:"分页数据"`
	Total int            `json:"total" dc:"总数"`
}
type AddPhotosReq struct {
	g.Meta     `path:"/app/v1/user/photos" method:"post" tags:"User" summary:"保存相册并触发人脸认证" security:"AppJWT"`
	ObjectKeys []string `json:"objectKeys" v:"required|length:1,9" dc:"图片对象键"`
}
type AddPhotosRes struct {
	Items []shared.Photo `json:"items" dc:"分页数据"`
	Total int            `json:"total" dc:"总数"`
}
type DeletePhotoReq struct {
	g.Meta `path:"/app/v1/user/photos/{id}" method:"delete" tags:"User" summary:"删除本人相册照片" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type DeletePhotoRes struct {
}
type VideosReq struct {
	g.Meta `path:"/app/v1/users/{userId}/videos" method:"get" tags:"User" summary:"用户审核通过视频本人可看审核状态" security:"AppJWT"`
	UserID int64 `json:"userId" v:"required|min:1" dc:"目标用户ID"`
	shared.Page
}
type VideosRes struct {
	Items []shared.Video `json:"items" dc:"分页数据"`
	Total int            `json:"total" dc:"总数"`
}
type AddVideoReq struct {
	g.Meta    `path:"/app/v1/user/videos" method:"post" tags:"User" summary:"提交视频待审核" security:"AppJWT"`
	ObjectKey string `json:"objectKey" v:"required|max-length:512" dc:"视频对象键"`
	SizeBytes int64  `json:"sizeBytes" v:"required|min:1" dc:"视频字节数"`
}
type AddVideoRes struct {
	ID     int64  `json:"id" dc:"视频ID"`
	Status string `json:"status" dc:"审核状态"`
}
type DeleteVideoReq struct {
	g.Meta `path:"/app/v1/user/videos/{id}" method:"delete" tags:"User" summary:"删除本人视频" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type DeleteVideoRes struct {
}
type PlayVideoReq struct {
	g.Meta `path:"/app/v1/user/videos/{id}/play" method:"post" tags:"User" summary:"确认配额后获取视频播放地址" security:"AppJWT"`
	ID     int64 `json:"id" v:"required|min:1" dc:"资源ID"`
}
type PlayVideoRes struct {
	URL       string `json:"url" dc:"临时播放地址"`
	ExpiresAt int64  `json:"expiresAt" dc:"过期时间"`
	Remaining int    `json:"remaining" dc:"剩余配额"`
}
type FollowReq struct {
	g.Meta `path:"/app/v1/users/{userId}/follow" method:"post" tags:"User" summary:"关注用户" security:"AppJWT"`
	UserID int64 `json:"userId" v:"required|min:1" dc:"目标用户ID"`
}
type FollowRes struct {
}
type UnfollowReq struct {
	g.Meta `path:"/app/v1/users/{userId}/follow" method:"delete" tags:"User" summary:"取消关注" security:"AppJWT"`
	UserID int64 `json:"userId" v:"required|min:1" dc:"目标用户ID"`
}
type UnfollowRes struct {
}
type FollowingReq struct {
	g.Meta `path:"/app/v1/user/following" method:"get" tags:"User" summary:"我的关注" security:"AppJWT"`
	shared.Page
}
type FollowingRes struct {
	Items []shared.UserCard `json:"items" dc:"分页数据"`
	Total int               `json:"total" dc:"总数"`
}
type FansReq struct {
	g.Meta `path:"/app/v1/user/fans" method:"get" tags:"User" summary:"我的粉丝" security:"AppJWT"`
	shared.Page
}
type FansRes struct {
	Items []shared.UserCard `json:"items" dc:"分页数据"`
	Total int               `json:"total" dc:"总数"`
}
type VisitorsReq struct {
	g.Meta `path:"/app/v1/user/visitors" method:"get" tags:"User" summary:"来访统计与会员脱敏预览" security:"AppJWT"`
	shared.Page
}
type VisitorsRes struct {
	Items      []Visitor `json:"items" dc:"分页数据"`
	Total      int       `json:"total" dc:"总数"`
	FullAccess bool      `json:"fullAccess" dc:"是否可见完整明细"`
}
type InteractionsReq struct {
	g.Meta `path:"/app/v1/user/interactions" method:"get" tags:"User" summary:"会员互动足迹" security:"AppJWT"`
	shared.Page
	Action string `json:"action" v:"in:wechat,chat,video" dc:"消耗动作"`
}
type InteractionsRes struct {
	Items []shared.UsageRecord `json:"items" dc:"分页数据"`
	Total int                  `json:"total" dc:"总数"`
}
type PrivacyReq struct {
	g.Meta `path:"/app/v1/user/privacy" method:"get" tags:"User" summary:"读取隐私设置" security:"AppJWT"`
}
type PrivacyRes struct {
	HideDistance   bool `json:"hideDistance" dc:"隐藏距离"`
	HideLocations  bool `json:"hideLocations" dc:"隐藏地点足迹"`
	InvisibleVisit bool `json:"invisibleVisit" dc:"隐身访问"`
	Effective      bool `json:"effective" dc:"SVIP有效时生效"`
}
type UpdatePrivacyReq struct {
	g.Meta         `path:"/app/v1/user/privacy" method:"put" tags:"User" summary:"更新SVIP三项隐私" security:"AppJWT"`
	HideDistance   bool `json:"hideDistance" dc:"隐藏距离"`
	HideLocations  bool `json:"hideLocations" dc:"隐藏地点足迹"`
	InvisibleVisit bool `json:"invisibleVisit" dc:"隐身访问"`
}
type UpdatePrivacyRes struct {
}
type Visitor struct {
	User          shared.UserCard `json:"user" dc:"访客脱敏名片"`
	VisitCount    int64           `json:"visitCount" dc:"访问次数"`
	LastVisitedAt int64           `json:"lastVisitedAt" dc:"最近访问时间"`
}
