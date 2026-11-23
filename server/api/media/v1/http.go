package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type PresignReq struct {
	g.Meta      `path:"/app/v1/media/presign" method:"post" tags:"Media" summary:"申请本人命名空间直传签名" security:"AppJWT"`
	Purpose     string `json:"purpose" v:"required|in:avatar,photo,video,moment,report,liveness" dc:"上传用途"`
	ContentType string `json:"contentType" v:"required|in:image/jpeg,image/png,video/mp4" dc:"媒体类型"`
	SizeBytes   int64  `json:"sizeBytes" v:"required|min:1" dc:"文件字节数"`
}
type PresignRes struct {
	ObjectKey string            `json:"objectKey" dc:"服务端分配对象键"`
	UploadURL string            `json:"uploadUrl" dc:"临时PUT地址"`
	Headers   map[string]string `json:"headers" dc:"必须携带的请求头"`
	ExpiresAt int64             `json:"expiresAt" dc:"失效时间"`
}
type CompleteReq struct {
	g.Meta    `path:"/app/v1/media/complete" method:"post" tags:"Media" summary:"直传完成检查内容安全并截帧" security:"AppJWT"`
	ObjectKey string `json:"objectKey" v:"required|max-length:512" dc:"本人对象键"`
}
type CompleteRes struct {
	ObjectKey string `json:"objectKey" dc:"审核通过的不可覆盖媒体键，保存资源时使用此键"`
	URL       string `json:"url" dc:"临时访问地址"`
	CoverKey  string `json:"coverKey" dc:"视频封面对象键"`
	Safe      bool   `json:"safe" dc:"安全检测通过"`
}
