package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"server/api/shared"
)

type CreateOrderReq struct {
	g.Meta    `path:"/app/v1/pay/orders" method:"post" tags:"Pay" summary:"创建会员订单" security:"AppJWT"`
	ProductID int64  `json:"productId" v:"required|min:1" dc:"商品ID"`
	Channel   string `json:"channel" v:"required|in:huawei_iap,alipay" dc:"支付渠道"`
}
type CreateOrderRes struct {
	Order             shared.Order `json:"order" dc:"订单"`
	AlipayOrderString string       `json:"alipayOrderString" dc:"支付宝签名串"`
	HuaweiProductID   string       `json:"huaweiProductId" dc:"华为商品ID"`
}
type OrdersReq struct {
	g.Meta `path:"/app/v1/pay/orders" method:"get" tags:"Pay" summary:"我的支付订单" security:"AppJWT"`
	shared.Page
}
type OrdersRes struct {
	Items []shared.Order `json:"items" dc:"分页数据"`
	Total int            `json:"total" dc:"总数"`
}
type OrderDetailReq struct {
	g.Meta  `path:"/app/v1/pay/orders/{orderNo}" method:"get" tags:"Pay" summary:"本人订单详情" security:"AppJWT"`
	OrderNo string `json:"orderNo" v:"required|max-length:64" dc:"业务订单号"`
}
type OrderDetailRes struct {
	Order shared.Order `json:"order" dc:"订单"`
}
type HuaweiVerifyReq struct {
	g.Meta        `path:"/app/v1/pay/huawei/verify" method:"post" tags:"Pay" summary:"华为凭证核销与幂等发货" security:"AppJWT"`
	OrderNo       string `json:"orderNo" v:"required|max-length:64" dc:"订单号"`
	PurchaseToken string `json:"purchaseToken" v:"required|max-length:8192" dc:"华为购买凭证"`
	PurchaseData  string `json:"purchaseData" v:"required|max-length:32768" dc:"华为购买数据"`
	Signature     string `json:"signature" v:"required|max-length:8192" dc:"华为签名"`
}
type HuaweiVerifyRes struct {
	Order shared.Order `json:"order" dc:"核销订单"`
}
type RestoreReq struct {
	g.Meta    `path:"/app/v1/pay/huawei/restore" method:"post" tags:"Pay" summary:"恢复掉单未发货订单" security:"AppJWT"`
	Purchases []HuaweiPurchase `json:"purchases" v:"required|length:1,50" dc:"华为历史有效购买凭证"`
}
type RestoreRes struct {
	Orders []shared.Order `json:"orders" dc:"补发订单"`
}
type AlipayNotifyReq struct {
	g.Meta      `path:"/callback/v1/alipay" method:"post" tags:"Pay" summary:"支付宝异步回调严格验签失败返回fail" mime:"application/x-www-form-urlencoded"`
	AppID       string `json:"app_id" v:"required" dc:"支付宝应用ID"`
	OutTradeNo  string `json:"out_trade_no" v:"required" dc:"商户订单号"`
	TradeNo     string `json:"trade_no" v:"required" dc:"支付宝交易号"`
	TradeStatus string `json:"trade_status" v:"required" dc:"交易状态"`
	TotalAmount string `json:"total_amount" v:"required" dc:"金额元"`
	Sign        string `json:"sign" v:"required" dc:"RSA2签名"`
	SignType    string `json:"sign_type" v:"required|in:RSA2" dc:"签名类型"`
}
type AlipayNotifyRes struct {
}
type HuaweiPurchase struct {
	OrderNo       string `json:"orderNo" v:"required" dc:"订单号"`
	PurchaseToken string `json:"purchaseToken" v:"required" dc:"华为购买凭证"`
	PurchaseData  string `json:"purchaseData" v:"required" dc:"华为购买数据"`
	Signature     string `json:"signature" v:"required" dc:"签名"`
}
