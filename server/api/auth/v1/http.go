package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type SMSReq struct {
	g.Meta   `path:"/app/v1/public/auth/sms" method:"post" tags:"Auth" summary:"发送四位短信验证码"`
	Phone    string `json:"phone" v:"required|regex:^1[3-9][0-9]{9}$" dc:"手机号"`
	Purpose  string `json:"purpose" v:"required|in:register,reset" dc:"用途"`
	DeviceID string `json:"deviceId" v:"required|max-length:128" dc:"设备唯一标识"`
}
type SMSRes struct {
	RetryAfter int `json:"retryAfter" dc:"重试间隔秒"`
}
type RegisterReq struct {
	g.Meta     `path:"/app/v1/public/auth/register" method:"post" tags:"Auth" summary:"注册账号"`
	Phone      string `json:"phone" v:"required|regex:^1[3-9][0-9]{9}$" dc:"手机号"`
	Password   string `json:"password" format:"password" v:"required|length:5,20" dc:"密码"`
	DeviceID   string `json:"deviceId" v:"required|max-length:128" dc:"设备唯一标识"`
	AgreeTerms bool   `json:"agreeTerms" v:"required|in:true" dc:"同意隐私及用户协议"`
	Code       string `json:"code" v:"required|regex:^[0-9]{4}$" dc:"四位验证码"`
}
type RegisterRes struct {
	Token          string `json:"token" dc:"登录令牌"`
	ExpiresAt      int64  `json:"expiresAt" dc:"令牌到期秒时间戳"`
	UserID         int64  `json:"userId" dc:"当前用户"`
	OnboardingStep int    `json:"onboardingStep" dc:"资料完善步骤"`
}
type LoginReq struct {
	g.Meta     `path:"/app/v1/public/auth/login" method:"post" tags:"Auth" summary:"手机号密码登录"`
	Phone      string `json:"phone" v:"required|regex:^1[3-9][0-9]{9}$" dc:"手机号"`
	Password   string `json:"password" format:"password" v:"required|length:5,20" dc:"密码"`
	DeviceID   string `json:"deviceId" v:"required|max-length:128" dc:"设备唯一标识"`
	AgreeTerms bool   `json:"agreeTerms" v:"required|in:true" dc:"同意隐私及用户协议"`
}
type LoginRes struct {
	Token          string `json:"token" dc:"登录令牌"`
	ExpiresAt      int64  `json:"expiresAt" dc:"令牌到期秒时间戳"`
	UserID         int64  `json:"userId" dc:"当前用户"`
	OnboardingStep int    `json:"onboardingStep" dc:"资料完善步骤"`
}
type ResetPasswordReq struct {
	g.Meta   `path:"/app/v1/public/auth/reset-password" method:"post" tags:"Auth" summary:"短信找回密码"`
	Phone    string `json:"phone" v:"required|regex:^1[3-9][0-9]{9}$" dc:"手机号"`
	Password string `json:"password" format:"password" v:"required|length:5,20" dc:"密码"`
	Code     string `json:"code" v:"required|regex:^[0-9]{4}$" dc:"四位验证码"`
	DeviceID string `json:"deviceId" v:"required|max-length:128" dc:"设备唯一标识"`
}
type ResetPasswordRes struct {
}
type ChangePasswordReq struct {
	g.Meta      `path:"/app/v1/auth/password" method:"put" tags:"Auth" summary:"修改密码" security:"AppJWT"`
	Password    string `json:"password" format:"password" v:"required|length:5,20" dc:"密码"`
	OldPassword string `json:"oldPassword" format:"password" v:"required|length:5,20" dc:"原密码"`
}
type ChangePasswordRes struct {
}
type LogoutReq struct {
	g.Meta `path:"/app/v1/auth/logout" method:"post" tags:"Auth" summary:"退出并撤销登录态" security:"AppJWT"`
}
type LogoutRes struct {
}
type DeactivateReq struct {
	g.Meta   `path:"/app/v1/auth/deactivate" method:"post" tags:"Auth" summary:"确认昵称注销账号" security:"AppJWT"`
	Nickname string `json:"nickname" v:"required|max-length:6" dc:"二次确认昵称"`
}
type DeactivateRes struct {
}
type DeviceReq struct {
	g.Meta    `path:"/app/v1/auth/device" method:"put" tags:"Auth" summary:"绑定设备与华为推送令牌" security:"AppJWT"`
	DeviceID  string `json:"deviceId" v:"required|max-length:128" dc:"设备唯一标识"`
	PushToken string `json:"pushToken" v:"max-length:4096" dc:"华为推送令牌"`
}
type DeviceRes struct {
}
