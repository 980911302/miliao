package report

import (
	"context"
	"encoding/json"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	v1 "server/api/report/v1"
	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/service"
)

type sReport struct{}

func init() { service.RegisterReport(&sReport{}) }

func (s *sReport) Create(ctx context.Context, req *v1.CreateReq) (*v1.CreateRes, error) {
	uid := identity.From(ctx).ID
	cnt, err := dao.Users.Ctx(ctx).Where("id", req.TargetUserID).Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	for _, k := range req.EvidenceKeys {
		if err = domain.VerifyOwnedSafeMedia(ctx, uid, k); err != nil {
			return nil, err
		}
	}
	keys := req.EvidenceKeys
	if keys == nil {
		keys = []string{}
	}
	keysJSON, err := json.Marshal(keys)
	if err != nil {
		return nil, err
	}
	row := g.Map{
		"user_id":        uid,
		"target_user_id": req.TargetUserID,
		"resource_type":  req.ResourceType,
		"content":        req.Content,
		"evidence_keys":  string(keysJSON),
		"status":         "pending",
	}
	if req.ResourceID > 0 {
		row["resource_id"] = req.ResourceID
	}
	id, err := dao.Reports.Ctx(ctx).Data(row).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	return &v1.CreateRes{ID: id}, nil
}

func (s *sReport) Mine(ctx context.Context, req *v1.MineReq) (*v1.MineRes, error) {
	uid := identity.From(ctx).ID
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	m := dao.Reports.Ctx(ctx).Where("user_id", uid)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var rows []entity.Reports
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.Report, 0, len(rows))
	for _, r := range rows {
		var keys []string
		if r.EvidenceKeys != "" {
			_ = json.Unmarshal([]byte(r.EvidenceKeys), &keys)
		}
		if keys == nil {
			keys = []string{}
		}
		items = append(items, shared.Report{
			ID:           r.Id,
			UserID:       r.UserId,
			TargetUserID: r.TargetUserId,
			ResourceType: r.ResourceType,
			ResourceID:   r.ResourceId,
			Content:      r.Content,
			EvidenceKeys: keys,
			Status:       r.Status,
			Resolution:   r.Resolution,
		})
	}
	return &v1.MineRes{Items: items, Total: total}, nil
}
