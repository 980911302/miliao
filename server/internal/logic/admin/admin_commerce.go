package admin

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"

	v1 "server/api/admin/v1"
	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/providers"
)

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

func (s *sAdmin) Products(ctx context.Context, req *v1.ProductsReq) (*v1.ProductsRes, error) {
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	m := dao.VipProducts.Ctx(ctx)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.VipProducts
	if err = m.OrderAsc("tier, price_fen, id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.Product, 0, len(rows))
	for _, r := range rows {
		items = append(items, shared.Product{
			ID:              r.Id,
			Tier:            r.Tier,
			Name:            r.Name,
			PriceFen:        r.PriceFen,
			Months:          r.Months,
			IsPermanent:     r.IsPermanent,
			HuaweiProductID: r.HuaweiProductId,
			Enabled:         r.Enabled,
			PayQuantity:     r.PayQuantity,
		})
	}
	return &v1.ProductsRes{Items: items, Total: total}, nil
}

func (s *sAdmin) CreateProduct(ctx context.Context, req *v1.CreateProductReq) (*v1.CreateProductRes, error) {
	if !req.IsPermanent && req.Months <= 0 {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	id, err := dao.VipProducts.Ctx(ctx).Data(g.Map{
		"tier":              req.Tier,
		"name":              strings.TrimSpace(req.Name),
		"price_fen":         req.PriceFen,
		"months":            req.Months,
		"is_permanent":      req.IsPermanent,
		"huawei_product_id": strings.TrimSpace(req.HuaweiProductID),
		"enabled":           req.Enabled,
	}).InsertAndGetId()
	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			return nil, gerror.NewCode(consts.ErrInvalidParam)
		}
		return nil, err
	}
	_ = auditLog(ctx, "vip.product.create", fmt.Sprintf("product:%d", id), req)
	return &v1.CreateProductRes{ID: id}, nil
}

func (s *sAdmin) UpdateProduct(ctx context.Context, req *v1.UpdateProductReq) (*v1.UpdateProductRes, error) {
	if !req.IsPermanent && req.Months <= 0 {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	cnt, err := dao.VipProducts.Ctx(ctx).Where("id", req.ID).Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	_, err = dao.VipProducts.Ctx(ctx).Where("id", req.ID).Data(g.Map{
		"tier":              req.Tier,
		"name":              strings.TrimSpace(req.Name),
		"price_fen":         req.PriceFen,
		"months":            req.Months,
		"is_permanent":      req.IsPermanent,
		"huawei_product_id": strings.TrimSpace(req.HuaweiProductID),
		"enabled":           req.Enabled,
		"updated_at":        time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "vip.product.update", fmt.Sprintf("product:%d", req.ID), req)
	return &v1.UpdateProductRes{}, nil
}

func (s *sAdmin) TierConfigs(ctx context.Context, _ *v1.TierConfigsReq) (*v1.TierConfigsRes, error) {
	var rows []entity.VipTierConfigs
	if err := dao.VipTierConfigs.Ctx(ctx).OrderAsc("tier").Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.TierConfig, 0, len(rows))
	for _, r := range rows {
		items = append(items, shared.TierConfig{
			Tier:        r.Tier,
			WechatQuota: r.WechatQuota,
			ChatQuota:   r.ChatQuota,
			VideoQuota:  r.VideoQuota,
		})
	}
	return &v1.TierConfigsRes{Items: items}, nil
}

func (s *sAdmin) UpdateTier(ctx context.Context, req *v1.UpdateTierReq) (*v1.UpdateTierRes, error) {
	_, err := dao.VipTierConfigs.Ctx(ctx).Where("tier", req.Tier).Data(g.Map{
		"wechat_quota": req.WechatQuota,
		"chat_quota":   req.ChatQuota,
		"video_quota":  req.VideoQuota,
		"updated_at":   time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "vip.tier.update", req.Tier, req)
	return &v1.UpdateTierRes{}, nil
}

func (s *sAdmin) filterOrdersModel(ctx context.Context, userID int64, orderNo, channel, status string) *gdb.Model {
	m := dao.Orders.Ctx(ctx)
	if userID > 0 {
		m = m.Where("user_id", userID)
	}
	if strings.TrimSpace(orderNo) != "" {
		m = m.Where("order_no", strings.TrimSpace(orderNo))
	}
	if channel != "" {
		m = m.Where("channel", channel)
	}
	if status != "" {
		m = m.Where("status", status)
	}
	return m
}

func (s *sAdmin) Orders(ctx context.Context, req *v1.OrdersReq) (*v1.OrdersRes, error) {
	m := s.filterOrdersModel(ctx, req.UserID, req.OrderNo, req.Channel, req.Status)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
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

func (s *sAdmin) ExportOrders(ctx context.Context, req *v1.ExportOrdersReq) (*v1.ExportOrdersRes, error) {
	m := s.filterOrdersModel(ctx, req.UserID, req.OrderNo, req.Channel, req.Status)
	var rows []entity.Orders
	if err := m.OrderDesc("id").Limit(5000).Scan(&rows); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"order_no", "user_id", "product_id", "channel", "status", "price_fen", "tier", "months", "is_permanent", "transaction_no", "created_at", "paid_at"})
	for _, r := range rows {
		paidAt := ""
		if r.PaidAt != nil {
			paidAt = r.PaidAt.String()
		}
		createdAt := ""
		if r.CreatedAt != nil {
			createdAt = r.CreatedAt.String()
		}
		_ = w.Write([]string{
			r.OrderNo,
			fmt.Sprintf("%d", r.UserId),
			fmt.Sprintf("%d", r.ProductId),
			r.Channel,
			r.Status,
			fmt.Sprintf("%d", r.PriceFen),
			r.Tier,
			fmt.Sprintf("%d", r.Months),
			fmt.Sprintf("%t", r.IsPermanent),
			r.TransactionNo,
			createdAt,
			paidAt,
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}

	storage, err := providers.NewStorage()
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("exports/orders/%s.csv", uuid.NewString())
	if err = storage.Put(ctx, key, bytes.NewReader(buf.Bytes()), int64(buf.Len()), "text/csv; charset=utf-8"); err != nil {
		return nil, err
	}
	u, err := storage.PresignGet(ctx, key)
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "orders.export", key, map[string]any{"count": len(rows)})
	return &v1.ExportOrdersRes{
		DownloadURL: u,
		ExpiresAt:   time.Now().Add(5 * time.Minute).Unix(),
	}, nil
}

func (s *sAdmin) Usage(ctx context.Context, req *v1.UsageReq) (*v1.UsageRes, error) {
	m := dao.VipUsageRecords.Ctx(ctx)
	if req.UserID > 0 {
		m = m.Where("user_id", req.UserID)
	}
	if req.UsageDate != "" {
		m = m.Where("usage_date", req.UsageDate)
	}
	if req.Action != "" {
		m = m.Where("action", req.Action)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	var rows []entity.VipUsageRecords
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.UsageRecord, 0, len(rows))
	for _, r := range rows {
		dateStr := ""
		if r.UsageDate != nil {
			dateStr = r.UsageDate.Format("Y-m-d")
		}
		items = append(items, shared.UsageRecord{
			ID:           r.Id,
			UserID:       r.UserId,
			TargetUserID: r.TargetUserId,
			Action:       r.Action,
			UsageDate:    dateStr,
			Refunded:     r.Refunded,
		})
	}
	return &v1.UsageRes{Items: items, Total: total}, nil
}

func grantCol(action string) string {
	switch action {
	case "wechat":
		return "wechat_granted"
	case "chat":
		return "chat_granted"
	case "video":
		return "video_granted"
	default:
		return ""
	}
}

func (s *sAdmin) RefundUsage(ctx context.Context, req *v1.RefundUsageReq) (*v1.RefundUsageRes, error) {
	err := g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		rows, e := tx.GetAll(`SELECT * FROM vip_usage_records WHERE id=$1 FOR UPDATE`, req.ID)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return gerror.NewCode(consts.ErrNotFound)
		}
		var rec entity.VipUsageRecords
		if e = rows[0].Struct(&rec); e != nil {
			return e
		}
		// 幂等退次：已退过直接成功返回，绝不重复加次
		if rec.Refunded {
			return nil
		}
		col := grantCol(rec.Action)
		if col == "" {
			return gerror.NewCode(consts.ErrInvalidParam)
		}
		if _, e = tx.Exec(`UPDATE vip_usage_records SET refunded=true, updated_at=now() WHERE id=$1`, rec.Id); e != nil {
			return e
		}
		dateStr := domain.TodayShanghaiStr()
		if rec.UsageDate != nil {
			dateStr = rec.UsageDate.Format("Y-m-d")
		}
		_, e = tx.Exec(fmt.Sprintf(`
			INSERT INTO vip_daily_usage(user_id, usage_date, %s)
			VALUES($1, $2::date, 1)
			ON CONFLICT (user_id, usage_date)
			DO UPDATE SET %s = vip_daily_usage.%s + 1, updated_at = now()
		`, col, col, col), rec.UserId, dateStr)
		if e != nil {
			return e
		}
		return auditLog(txCtx, "vip.usage.refund", fmt.Sprintf("usage:%d", req.ID), req)
	})
	if err != nil {
		return nil, err
	}
	return &v1.RefundUsageRes{}, nil
}

func (s *sAdmin) GrantQuota(ctx context.Context, req *v1.GrantQuotaReq) (*v1.GrantQuotaRes, error) {
	col := grantCol(req.Action)
	if col == "" {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	cnt, err := dao.Users.Ctx(ctx).Where("id", req.UserID).Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	today := domain.TodayShanghaiStr()
	_, err = g.DB().Ctx(ctx).Exec(ctx, fmt.Sprintf(`
		INSERT INTO vip_daily_usage(user_id, usage_date, %s)
		VALUES($1, $2::date, $3)
		ON CONFLICT (user_id, usage_date)
		DO UPDATE SET %s = vip_daily_usage.%s + $3, updated_at = now()
	`, col, col, col), req.UserID, today, req.Count)
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "vip.quota.grant", fmt.Sprintf("user:%d", req.UserID), req)
	return &v1.GrantQuotaRes{}, nil
}
