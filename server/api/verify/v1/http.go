package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type StatusReq struct {
	g.Meta `path:"/app/v1/verify/status" method:"get" tags:"Verify" summary:"三项认证状态" security:"AppJWT"`
}
type StatusRes struct {
	RealPerson bool `json:"realPerson" dc:"真人认证"`
	Album      bool `json:"album" dc:"相册认证"`
	Video      bool `json:"video" dc:"视频认证"`
}
type FaceQualityReq struct {
	g.Meta    `path:"/app/v1/verify/face-quality" method:"post" tags:"Verify" summary:"头像正面人脸质量检测" security:"AppJWT"`
	AvatarKey string `json:"avatarKey" v:"required" dc:"头像对象键"`
}
type FaceQualityRes struct {
	Passed bool   `json:"passed" dc:"是否通过"`
	Reason string `json:"reason" dc:"原因"`
}
type LivenessSessionReq struct {
	g.Meta `path:"/app/v1/verify/liveness-session" method:"post" tags:"Verify" summary:"创建真人活体采集会话" security:"AppJWT"`
}
type LivenessSessionRes struct {
	SessionID string `json:"sessionId" dc:"活体会话"`
	SDKToken  string `json:"sdkToken" dc:"端侧SDK凭证"`
	ExpiresAt int64  `json:"expiresAt" dc:"失效时间"`
}
type RealPersonReq struct {
	g.Meta      `path:"/app/v1/verify/real-person" method:"post" tags:"Verify" summary:"验证活体并对比当前头像" security:"AppJWT"`
	SessionID   string `json:"sessionId" v:"required" dc:"活体会话"`
	EvidenceKey string `json:"evidenceKey" v:"required" dc:"活体证据键"`
}
type RealPersonRes struct {
	Verified bool    `json:"verified" dc:"是否认证成功"`
	Score    float64 `json:"score" dc:"匹配分数"`
}
