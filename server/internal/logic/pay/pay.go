package pay

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"

	v1 "server/api/pay/v1"
	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/service"
)

type sPay struct{}

func init() { service.RegisterPay(&sPay{}) }

func toSharedOrder(r entity.Orders) shared.Order {
	var created int64
	if r.CreatedAt != nil {
		created = r.CreatedAt.Unix()
	}
	var paid *int64
	if r.PaidAt != nil && !r.PaidAt.IsZero() {
		ts := r.PaidAt.Unix()
		paid = &ts
	}
	return shared.Order{
		OrderNo:     r.OrderNo,
		UserID:      r.UserId,
		ProductID:   r.ProductId,
		Channel:     r.Channel,
		Status:      r.Status,
		PriceFen:    r.PriceFen,
		Tier:        r.Tier,
		Months:      r.Months,
		IsPermanent: r.IsPermanent,
		CreatedAt:   created,
		PaidAt:      paid,
	}
}

func (s *sPay) CreateOrder(ctx context.Context, req *v1.CreateOrderReq) (*v1.CreateOrderRes, error) {
	uid := identity.From(ctx).ID
	activeChannel, err := configcenter.Decode[string](ctx, "app.payChannel")
	if err != nil {
		return nil, err
	}
	if req.Channel != activeChannel {
		return nil, gerror.NewCode(consts.ErrChannelDisabled)
	}

	var prod *entity.VipProducts
	if err = dao.VipProducts.Ctx(ctx).Where("id", req.ProductID).Where("enabled", true).Scan(&prod); err != nil {
		return nil, err
	}
	if prod == nil {
		return nil, gerror.NewCode(consts.ErrProductNotFound)
	}

	orderNo := fmt.Sprintf("ML%s%s", time.Now().In(domain.ShanghaiLoc).Format("20060102150405"), strings.ReplaceAll(uuid.NewString(), "-", "")[:8])
	snapshotBytes, err := json.Marshal(shared.Product{
		ID:              prod.Id,
		Tier:            prod.Tier,
		Name:            prod.Name,
		PriceFen:        prod.PriceFen,
		Months:          prod.Months,
		IsPermanent:     prod.IsPermanent,
		HuaweiProductID: prod.HuaweiProductId,
		Enabled:         prod.Enabled,
	})
	if err != nil {
		return nil, err
	}

	var alipayOrderStr string
	if req.Channel == "alipay" {
		alipayOrderStr, err = providers.BuildAlipayOrderString(orderNo, prod.Name, prod.PriceFen)
		if err != nil {
			return nil, err
		}
	}

	if _, err = dao.Orders.Ctx(ctx).Data(g.Map{
		"order_no":         orderNo,
		"user_id":          uid,
		"product_id":       prod.Id,
		"channel":          req.Channel,
		"status":           "pending",
		"price_fen":        prod.PriceFen,
		"tier":             prod.Tier,
		"months":           prod.Months,
		"is_permanent":     prod.IsPermanent,
		"product_snapshot": string(snapshotBytes),
	}).Insert(); err != nil {
		return nil, err
	}

	var row *entity.Orders
	if err = dao.Orders.Ctx(ctx).Where("order_no", orderNo).Scan(&row); err != nil {
		return nil, err
	}
	return &v1.CreateOrderRes{
		Order:             toSharedOrder(*row),
		AlipayOrderString: alipayOrderStr,
		HuaweiProductID:   prod.HuaweiProductId,
	}, nil
}

func (s *sPay) Orders(ctx context.Context, req *v1.OrdersReq) (*v1.OrdersRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	m := dao.Orders.Ctx(ctx).Where("user_id", uid)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.Orders
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.Order, 0, len(rows))
	for _, r := range rows {
		items = append(items, toSharedOrder(r))
	}
	return &v1.OrdersRes{Items: items, Total: total}, nil
}

func (s *sPay) OrderDetail(ctx context.Context, req *v1.OrderDetailReq) (*v1.OrderDetailRes, error) {
	uid := identity.From(ctx).ID
	var row *entity.Orders
	if err := dao.Orders.Ctx(ctx).Where("order_no", req.OrderNo).Scan(&row); err != nil {
		return nil, err
	}
	if row == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	if row.UserId != uid {
		return nil, gerror.NewCode(consts.ErrNotResourceOwner)
	}
	return &v1.OrderDetailRes{Order: toSharedOrder(*row)}, nil
}

func settleOrderPaid(ctx context.Context, orderNo, txNo, purchaseTokenHash string) (shared.Order, error) {
	var settled entity.Orders
	err := g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		rows, e := tx.GetAll(`SELECT * FROM orders WHERE order_no=$1 FOR UPDATE`, orderNo)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return gerror.NewCode(consts.ErrNotFound)
		}
		var order entity.Orders
		if e = rows[0].Struct(&order); e != nil {
			return e
		}

		// 检查交易流水与华为凭证是否已被其他订单核销（防重放）
		var dup *entity.Orders
		if e = dao.Orders.Ctx(txCtx).Where("transaction_no", txNo).Scan(&dup); e != nil {
			return e
		}
		if dup != nil && dup.OrderNo != order.OrderNo {
			return gerror.NewCode(consts.ErrOrderAlreadyProcessed)
		}
		if purchaseTokenHash != "" {
			var dupTok *entity.Orders
			if e = dao.Orders.Ctx(txCtx).Where("purchase_token_hash", purchaseTokenHash).Scan(&dupTok); e != nil {
				return e
			}
			if dupTok != nil && dupTok.OrderNo != order.OrderNo {
				return gerror.NewCode(consts.ErrOrderAlreadyProcessed)
			}
		}

		if order.Status == "paid" {
			settled = order
			return nil
		}
		if order.Status != "pending" {
			return gerror.NewCode(consts.ErrPaymentVerifyFailed)
		}

		now := time.Now()
		upd := g.Map{
			"status":         "paid",
			"transaction_no": txNo,
			"paid_at":        now,
			"updated_at":     now,
		}
		if purchaseTokenHash != "" {
			upd["purchase_token_hash"] = purchaseTokenHash
		}
		if _, e = dao.Orders.Ctx(txCtx).Where("id", order.Id).Data(upd).Update(); e != nil {
			if strings.Contains(e.Error(), "23505") || strings.Contains(strings.ToLower(e.Error()), "duplicate") {
				return gerror.NewCode(consts.ErrOrderAlreadyProcessed)
			}
			return e
		}

		// 独立累加销量计数，绝不混用 is_permanent
		if _, e = tx.Exec(`UPDATE vip_products SET pay_quantity = pay_quantity + 1, updated_at = now() WHERE id = $1`, order.ProductId); e != nil {
			return e
		}

		// 独立档位会员续期 / 永久开通（同一档位有效期累加；VIP 与 SVIP 独立并存）
		memRows, e := tx.GetAll(`SELECT * FROM user_memberships WHERE user_id=$1 AND tier=$2 FOR UPDATE`, order.UserId, order.Tier)
		if e != nil {
			return e
		}
		var newPermanent bool
		var newExpires *time.Time
		if len(memRows) > 0 {
			var cur entity.UserMemberships
			if e = memRows[0].Struct(&cur); e != nil {
				return e
			}
			if cur.IsPermanent || order.IsPermanent {
				newPermanent = true
				newExpires = nil
			} else {
				base := now
				if cur.ExpiresAt != nil && cur.ExpiresAt.Time.After(now) {
					base = cur.ExpiresAt.Time
				}
				t := base.AddDate(0, order.Months, 0)
				newExpires = &t
			}
			_, e = tx.Exec(`UPDATE user_memberships SET is_permanent=$1, expires_at=$2, updated_at=now() WHERE id=$3`,
				newPermanent, newExpires, cur.Id)
			if e != nil {
				return e
			}
		} else {
			if order.IsPermanent {
				newPermanent = true
				newExpires = nil
			} else {
				t := now.AddDate(0, order.Months, 0)
				newExpires = &t
			}
			_, e = tx.Exec(`INSERT INTO user_memberships(user_id, tier, is_permanent, expires_at) VALUES($1,$2,$3,$4)`,
				order.UserId, order.Tier, newPermanent, newExpires)
			if e != nil {
				return e
			}
		}

		if e = dao.Orders.Ctx(txCtx).Where("id", order.Id).Scan(&settled); e != nil {
			return e
		}
		return nil
	})
	if err != nil {
		return shared.Order{}, err
	}
	return toSharedOrder(settled), nil
}

func (s *sPay) verifyAndSettleHuawei(ctx context.Context, uid int64, p v1.HuaweiPurchase) (shared.Order, error) {
	var order *entity.Orders
	if err := dao.Orders.Ctx(ctx).Where("order_no", p.OrderNo).Scan(&order); err != nil {
		return shared.Order{}, err
	}
	if order == nil {
		return shared.Order{}, gerror.NewCode(consts.ErrNotFound)
	}
	if order.UserId != uid {
		return shared.Order{}, gerror.NewCode(consts.ErrNotResourceOwner)
	}
	if order.Channel != "huawei_iap" {
		return shared.Order{}, gerror.NewCode(consts.ErrPaymentVerifyFailed)
	}

	receipt, err := providers.VerifyHuaweiIAP(p.PurchaseToken, p.PurchaseData, p.Signature)
	if err != nil {
		return shared.Order{}, gerror.NewCode(consts.ErrPaymentVerifyFailed)
	}
	var prod *entity.VipProducts
	if err = dao.VipProducts.Ctx(ctx).Where("id", order.ProductId).Scan(&prod); err != nil {
		return shared.Order{}, err
	}
	if prod == nil || prod.HuaweiProductId != receipt.ProductID {
		return shared.Order{}, gerror.NewCode(consts.ErrPaymentVerifyFailed)
	}
	return settleOrderPaid(ctx, order.OrderNo, receipt.TransactionNo, receipt.PurchaseTokenHash)
}

func (s *sPay) HuaweiVerify(ctx context.Context, req *v1.HuaweiVerifyReq) (*v1.HuaweiVerifyRes, error) {
	uid := identity.From(ctx).ID
	order, err := s.verifyAndSettleHuawei(ctx, uid, v1.HuaweiPurchase{
		OrderNo:       req.OrderNo,
		PurchaseToken: req.PurchaseToken,
		PurchaseData:  req.PurchaseData,
		Signature:     req.Signature,
	})
	if err != nil {
		return nil, err
	}
	return &v1.HuaweiVerifyRes{Order: order}, nil
}

func (s *sPay) Restore(ctx context.Context, req *v1.RestoreReq) (*v1.RestoreRes, error) {
	uid := identity.From(ctx).ID
	orders := make([]shared.Order, 0, len(req.Purchases))
	for _, p := range req.Purchases {
		order, err := s.verifyAndSettleHuawei(ctx, uid, p)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return &v1.RestoreRes{Orders: orders}, nil
}

func (s *sPay) AlipayNotify(ctx context.Context, req *v1.AlipayNotifyReq) (*v1.AlipayNotifyRes, error) {
	params := identity.CallbackForm(ctx)
	if len(params) == 0 {
		params = map[string]string{
			"app_id":       req.AppID,
			"out_trade_no": req.OutTradeNo,
			"trade_no":     req.TradeNo,
			"trade_status": req.TradeStatus,
			"total_amount": req.TotalAmount,
			"sign":         req.Sign,
			"sign_type":    req.SignType,
		}
	}
	if err := providers.VerifyAlipayNotify(params); err != nil {
		return nil, gerror.NewCode(consts.ErrPaymentVerifyFailed)
	}
	status := params["trade_status"]
	if status != "TRADE_SUCCESS" && status != "TRADE_FINISHED" {
		return nil, gerror.NewCode(consts.ErrPaymentVerifyFailed)
	}
	var order *entity.Orders
	if err := dao.Orders.Ctx(ctx).Where("order_no", params["out_trade_no"]).Scan(&order); err != nil {
		return nil, err
	}
	if order == nil || order.Channel != "alipay" || providers.FormatFenYuan(order.PriceFen) != params["total_amount"] {
		return nil, gerror.NewCode(consts.ErrPaymentVerifyFailed)
	}
	txNo := "alipay:" + params["trade_no"]
	if _, err := settleOrderPaid(ctx, order.OrderNo, txNo, ""); err != nil {
		return nil, err
	}
	return &v1.AlipayNotifyRes{}, nil
}
