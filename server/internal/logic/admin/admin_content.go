package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"

	v1 "server/api/admin/v1"
	"server/api/shared"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
)

func (s *sAdmin) Videos(ctx context.Context, req *v1.VideosReq) (*v1.VideosRes, error) {
	m := dao.UserVideos.Ctx(ctx).WhereNull("deleted_at")
	if req.UserID > 0 {
		m = m.Where("user_id", req.UserID)
	}
	if req.Status != "" {
		m = m.Where("status", req.Status)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	var rows []entity.UserVideos
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	storage := storageOrNil()
	items := make([]shared.Video, 0, len(rows))
	for _, r := range rows {
		var ts int64
		if r.CreatedAt != nil {
			ts = r.CreatedAt.Unix()
		}
		items = append(items, shared.Video{
			ID:        r.Id,
			UserID:    r.UserId,
			CoverURL:  domain.PresignURL(ctx, storage, r.CoverKey),
			Status:    r.Status,
			Reason:    r.ReviewReason,
			CreatedAt: ts,
		})
	}
	return &v1.VideosRes{Items: items, Total: total}, nil
}

func (s *sAdmin) ReviewVideo(ctx context.Context, req *v1.ReviewVideoReq) (*v1.ReviewVideoRes, error) {
	adminID := identity.From(ctx).ID
	err := g.DB().Transaction(ctx, func(txCtx context.Context, _ gdb.TX) error {
		var video *entity.UserVideos
		if e := dao.UserVideos.Ctx(txCtx).Where("id", req.ID).WhereNull("deleted_at").Scan(&video); e != nil {
			return e
		}
		if video == nil {
			return gerror.NewCode(consts.ErrNotFound)
		}
		if _, e := dao.UserVideos.Ctx(txCtx).Where("id", req.ID).Data(g.Map{
			"status":        req.Status,
			"review_reason": strings.TrimSpace(req.Reason),
			"reviewed_by":   adminID,
			"updated_at":    time.Now(),
		}).Update(); e != nil {
			return e
		}
		approvedCnt, e := dao.UserVideos.Ctx(txCtx).Where("user_id", video.UserId).Where("status", "approved").WhereNull("deleted_at").Count()
		if e != nil {
			return e
		}
		videoVerified := approvedCnt > 0
		if _, e = dao.UserProfiles.Ctx(txCtx).Where("user_id", video.UserId).Data(g.Map{
			"is_video_verified": videoVerified,
			"updated_at":        time.Now(),
		}).Update(); e != nil {
			return e
		}
		if _, e = dao.UserVerifications.Ctx(txCtx).Data(g.Map{
			"user_id": video.UserId,
			"kind":    "video",
			"status":  req.Status,
			"reason":  strings.TrimSpace(req.Reason),
		}).Insert(); e != nil {
			return e
		}
		return auditLog(txCtx, "video.review", fmt.Sprintf("video:%d", req.ID), req)
	})
	if err != nil {
		return nil, err
	}
	return &v1.ReviewVideoRes{}, nil
}

func (s *sAdmin) Moments(ctx context.Context, req *v1.MomentsReq) (*v1.MomentsRes, error) {
	m := dao.Moments.Ctx(ctx).WhereNull("deleted_at")
	if req.UserID > 0 {
		m = m.Where("user_id", req.UserID)
	}
	if strings.TrimSpace(req.City) != "" {
		m = m.Where("city", strings.TrimSpace(req.City))
	}
	if strings.TrimSpace(req.Keyword) != "" {
		m = m.Where("content ILIKE ?", "%"+strings.TrimSpace(req.Keyword)+"%")
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	var rows []entity.Moments
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	authorIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		authorIDs = append(authorIDs, r.UserId)
	}
	storage := storageOrNil()
	cards, err := domain.BuildUserCards(ctx, nil, nil, authorIDs, storage)
	if err != nil {
		return nil, err
	}
	items := make([]shared.Moment, 0, len(rows))
	for _, r := range rows {
		var rawKeys []string
		if r.MediaKeys != "" {
			_ = json.Unmarshal([]byte(r.MediaKeys), &rawKeys)
		}
		urls := make([]string, 0, len(rawKeys))
		for _, k := range rawKeys {
			urls = append(urls, domain.PresignURL(ctx, storage, k))
		}
		var created int64
		if r.CreatedAt != nil {
			created = r.CreatedAt.Unix()
		}
		likeCnt, _ := dao.MomentLikes.Ctx(ctx).Where("moment_id", r.Id).Count()
		items = append(items, shared.Moment{
			ID:        r.Id,
			Author:    cards[r.UserId],
			Kind:      r.Kind,
			Content:   r.Content,
			MediaURLs: urls,
			CoverURL:  domain.PresignURL(ctx, storage, r.CoverKey),
			City:      r.City,
			IPRegion:  r.IpRegion,
			LikeCount: likeCnt,
			CreatedAt: created,
		})
	}
	return &v1.MomentsRes{Items: items, Total: total}, nil
}

func (s *sAdmin) RemoveMoments(ctx context.Context, req *v1.RemoveMomentsReq) (*v1.RemoveMomentsRes, error) {
	cnt, err := dao.Moments.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrMomentNotFound)
	}
	_, err = dao.Moments.Ctx(ctx).Where("id", req.ID).Data(g.Map{"deleted_at": time.Now(), "updated_at": time.Now()}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "moment.remove", fmt.Sprintf("moment:%d", req.ID), map[string]any{"reason": req.Reason})
	return &v1.RemoveMomentsRes{}, nil
}

func (s *sAdmin) Invitations(ctx context.Context, req *v1.InvitationsReq) (*v1.InvitationsRes, error) {
	m := dao.Invitations.Ctx(ctx).WhereNull("deleted_at")
	if req.UserID > 0 {
		m = m.Where("user_id", req.UserID)
	}
	if strings.TrimSpace(req.City) != "" {
		c := strings.TrimSpace(req.City)
		m = m.Where("(origin_city = ? OR destination_city = ?)", c, c)
	}
	if strings.TrimSpace(req.Keyword) != "" {
		m = m.Where("(plan ILIKE ? OR poi_name ILIKE ?)", "%"+strings.TrimSpace(req.Keyword)+"%", "%"+strings.TrimSpace(req.Keyword)+"%")
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	var rows []entity.Invitations
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	authorIDs := make([]int64, 0, len(rows))
	for _, r := range rows {
		authorIDs = append(authorIDs, r.UserId)
	}
	cards, err := domain.BuildUserCards(ctx, nil, nil, authorIDs, storageOrNil())
	if err != nil {
		return nil, err
	}
	items := make([]shared.Invitation, 0, len(rows))
	for _, r := range rows {
		starts, ends := "", ""
		if r.StartsOn != nil {
			starts = r.StartsOn.Format("Y-m-d")
		}
		if r.EndsOn != nil {
			ends = r.EndsOn.Format("Y-m-d")
		}
		var created int64
		if r.CreatedAt != nil {
			created = r.CreatedAt.Unix()
		}
		items = append(items, shared.Invitation{
			ID:              r.Id,
			Author:          cards[r.UserId],
			Scene:           r.Scene,
			OriginCity:      r.OriginCity,
			DestinationCity: r.DestinationCity,
			StartsOn:        starts,
			EndsOn:          ends,
			Plan:            r.Plan,
			POIName:         r.PoiName,
			Latitude:        r.Latitude,
			Longitude:       r.Longitude,
			CreatedAt:       created,
		})
	}
	return &v1.InvitationsRes{Items: items, Total: total}, nil
}

func (s *sAdmin) RemoveInvitations(ctx context.Context, req *v1.RemoveInvitationsReq) (*v1.RemoveInvitationsRes, error) {
	cnt, err := dao.Invitations.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrInvitationNotFound)
	}
	_, err = dao.Invitations.Ctx(ctx).Where("id", req.ID).Data(g.Map{"deleted_at": time.Now(), "updated_at": time.Now()}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "invitation.remove", fmt.Sprintf("invitation:%d", req.ID), map[string]any{"reason": req.Reason})
	return &v1.RemoveInvitationsRes{}, nil
}

func (s *sAdmin) Messages(ctx context.Context, req *v1.MessagesReq) (*v1.MessagesRes, error) {
	m := dao.ImMessages.Ctx(ctx)
	if req.FromUserID > 0 {
		m = m.Where("from_user_id", req.FromUserID)
	}
	if req.ToUserID > 0 {
		m = m.Where("to_user_id", req.ToUserID)
	}
	if req.MsgType != "" {
		m = m.Where("msg_type", req.MsgType)
	}
	if req.FromTime > 0 {
		m = m.WhereGTE("created_at", time.Unix(req.FromTime, 0))
	}
	if req.ToTime > 0 {
		m = m.WhereLTE("created_at", time.Unix(req.ToTime, 0))
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	var rows []entity.ImMessages
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.Message, 0, len(rows))
	for _, r := range rows {
		var sent int64
		if r.CreatedAt != nil {
			sent = r.CreatedAt.Unix()
		}
		items = append(items, shared.Message{
			ID:         r.Id,
			ConvID:     r.ConvId,
			FromUserID: r.FromUserId,
			ToUserID:   r.ToUserId,
			Content:    r.Content,
			MsgType:    r.MsgType,
			SentAt:     sent,
		})
	}
	return &v1.MessagesRes{Items: items, Total: total}, nil
}

func (s *sAdmin) Reports(ctx context.Context, req *v1.ReportsReq) (*v1.ReportsRes, error) {
	m := dao.Reports.Ctx(ctx)
	if req.Status != "" {
		m = m.Where("status", req.Status)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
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
	return &v1.ReportsRes{Items: items, Total: total}, nil
}

func (s *sAdmin) ResolveReport(ctx context.Context, req *v1.ResolveReportReq) (*v1.ResolveReportRes, error) {
	cnt, err := dao.Reports.Ctx(ctx).Where("id", req.ID).Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	_, err = dao.Reports.Ctx(ctx).Where("id", req.ID).Data(g.Map{
		"status":     req.Status,
		"resolution": strings.TrimSpace(req.Resolution),
		"handled_by": identity.From(ctx).ID,
		"updated_at": time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "report.resolve", fmt.Sprintf("report:%d", req.ID), req)
	return &v1.ResolveReportRes{}, nil
}

func (s *sAdmin) BannedDevices(ctx context.Context, req *v1.BannedDevicesReq) (*v1.BannedDevicesRes, error) {
	m := dao.BannedDevices.Ctx(ctx)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	var rows []entity.BannedDevices
	if err = m.OrderDesc("created_at").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]v1.BannedDevice, 0, len(rows))
	for _, r := range rows {
		var ts int64
		if r.CreatedAt != nil {
			ts = r.CreatedAt.Unix()
		}
		items = append(items, v1.BannedDevice{DeviceID: r.DeviceId, Reason: r.Reason, CreatedAt: ts})
	}
	return &v1.BannedDevicesRes{Items: items, Total: total}, nil
}

func (s *sAdmin) UnbanDevice(ctx context.Context, req *v1.UnbanDeviceReq) (*v1.UnbanDeviceRes, error) {
	_, err := dao.BannedDevices.Ctx(ctx).Where("device_id", req.DeviceID).Delete()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "device.unban", req.DeviceID, map[string]any{})
	return &v1.UnbanDeviceRes{}, nil
}

func (s *sAdmin) News(ctx context.Context, req *v1.NewsReq) (*v1.NewsRes, error) {
	m := dao.TourismNews.Ctx(ctx).WhereNull("deleted_at")
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	var rows []entity.TourismNews
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	storage := storageOrNil()
	items := make([]shared.News, 0, len(rows))
	for _, r := range rows {
		var ts int64
		if r.CreatedAt != nil {
			ts = r.CreatedAt.Unix()
		}
		items = append(items, shared.News{
			ID:        r.Id,
			Title:     r.Title,
			CoverURL:  domain.PresignURL(ctx, storage, r.CoverKey),
			Content:   r.Content,
			Published: r.Published,
			CreatedAt: ts,
		})
	}
	return &v1.NewsRes{Items: items, Total: total}, nil
}

func (s *sAdmin) CreateNews(ctx context.Context, req *v1.CreateNewsReq) (*v1.CreateNewsRes, error) {
	id, err := dao.TourismNews.Ctx(ctx).Data(g.Map{
		"title":     strings.TrimSpace(req.Title),
		"cover_key": strings.TrimSpace(req.CoverKey),
		"content":   req.Content,
		"published": req.Published,
		"author_id": identity.From(ctx).ID,
	}).InsertAndGetId()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "news.create", fmt.Sprintf("news:%d", id), map[string]any{"title": req.Title, "published": req.Published})
	return &v1.CreateNewsRes{ID: id}, nil
}

func (s *sAdmin) UpdateNews(ctx context.Context, req *v1.UpdateNewsReq) (*v1.UpdateNewsRes, error) {
	cnt, err := dao.TourismNews.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	_, err = dao.TourismNews.Ctx(ctx).Where("id", req.ID).Data(g.Map{
		"title":      strings.TrimSpace(req.Title),
		"cover_key":  strings.TrimSpace(req.CoverKey),
		"content":    req.Content,
		"published":  req.Published,
		"updated_at": time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "news.update", fmt.Sprintf("news:%d", req.ID), map[string]any{"title": req.Title, "published": req.Published})
	return &v1.UpdateNewsRes{}, nil
}

func (s *sAdmin) DeleteNews(ctx context.Context, req *v1.DeleteNewsReq) (*v1.DeleteNewsRes, error) {
	cnt, err := dao.TourismNews.Ctx(ctx).Where("id", req.ID).WhereNull("deleted_at").Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	_, err = dao.TourismNews.Ctx(ctx).Where("id", req.ID).Data(g.Map{"deleted_at": time.Now(), "updated_at": time.Now()}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "news.delete", fmt.Sprintf("news:%d", req.ID), map[string]any{})
	return &v1.DeleteNewsRes{}, nil
}

func (s *sAdmin) Admins(ctx context.Context, req *v1.AdminsReq) (*v1.AdminsRes, error) {
	m := dao.AdminUsers.Ctx(ctx)
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	_, pageSize, offset := domain.NormalizePage(req.Page.Page, req.PageSize)
	var rows []entity.AdminUsers
	if err = m.OrderDesc("id").Limit(pageSize).Offset(offset).Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.AdminUser, 0, len(rows))
	for _, r := range rows {
		items = append(items, shared.AdminUser{ID: r.Id, Username: r.Username, RoleID: r.RoleId, Status: r.Status})
	}
	return &v1.AdminsRes{Items: items, Total: total}, nil
}

func (s *sAdmin) CreateAdmin(ctx context.Context, req *v1.CreateAdminReq) (*v1.CreateAdminRes, error) {
	cnt, err := dao.AdminRoles.Ctx(ctx).Where("id", req.RoleID).Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	id, err := dao.AdminUsers.Ctx(ctx).Data(g.Map{
		"username":      strings.TrimSpace(req.Username),
		"password_hash": string(hash),
		"role_id":       req.RoleID,
		"status":        "active",
	}).InsertAndGetId()
	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			return nil, gerror.NewCode(consts.ErrInvalidParam)
		}
		return nil, err
	}
	_ = auditLog(ctx, "admin.create", fmt.Sprintf("admin:%d", id), map[string]any{"username": req.Username, "roleId": req.RoleID})
	return &v1.CreateAdminRes{ID: id}, nil
}

func (s *sAdmin) UpdateAdmin(ctx context.Context, req *v1.UpdateAdminReq) (*v1.UpdateAdminRes, error) {
	cnt, err := dao.AdminRoles.Ctx(ctx).Where("id", req.RoleID).Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	var cur *entity.AdminUsers
	if err = dao.AdminUsers.Ctx(ctx).Where("id", req.ID).Scan(&cur); err != nil {
		return nil, err
	}
	if cur == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	upd := g.Map{
		"role_id":    req.RoleID,
		"status":     req.Status,
		"updated_at": time.Now(),
	}
	if req.Status != "active" || cur.RoleId != req.RoleID {
		upd["token_version"] = gdb.Raw("token_version + 1")
	}
	if _, err = dao.AdminUsers.Ctx(ctx).Where("id", req.ID).Data(upd).Update(); err != nil {
		return nil, err
	}
	_, _ = g.Redis().Do(ctx, "DEL", fmt.Sprintf("miliao:token_version:admin:%d", req.ID))
	_ = auditLog(ctx, "admin.update", fmt.Sprintf("admin:%d", req.ID), req)
	return &v1.UpdateAdminRes{}, nil
}

func (s *sAdmin) Roles(ctx context.Context, _ *v1.RolesReq) (*v1.RolesRes, error) {
	var rows []entity.AdminRoles
	if err := dao.AdminRoles.Ctx(ctx).OrderAsc("id").Scan(&rows); err != nil {
		return nil, err
	}
	items := make([]shared.Role, 0, len(rows))
	for _, r := range rows {
		var perms []string
		if r.Permissions != "" {
			_ = json.Unmarshal([]byte(r.Permissions), &perms)
		}
		if perms == nil {
			perms = []string{}
		}
		items = append(items, shared.Role{ID: r.Id, Name: r.Name, Permissions: perms})
	}
	return &v1.RolesRes{Items: items}, nil
}

func (s *sAdmin) CreateRole(ctx context.Context, req *v1.CreateRoleReq) (*v1.CreateRoleRes, error) {
	permsJSON, err := json.Marshal(req.Permissions)
	if err != nil {
		return nil, err
	}
	id, err := dao.AdminRoles.Ctx(ctx).Data(g.Map{
		"name":        strings.TrimSpace(req.Name),
		"permissions": string(permsJSON),
	}).InsertAndGetId()
	if err != nil {
		if strings.Contains(err.Error(), "23505") {
			return nil, gerror.NewCode(consts.ErrInvalidParam)
		}
		return nil, err
	}
	_ = auditLog(ctx, "role.create", fmt.Sprintf("role:%d", id), req)
	return &v1.CreateRoleRes{ID: id}, nil
}

func (s *sAdmin) UpdateRole(ctx context.Context, req *v1.UpdateRoleReq) (*v1.UpdateRoleRes, error) {
	cnt, err := dao.AdminRoles.Ctx(ctx).Where("id", req.ID).Count()
	if err != nil {
		return nil, err
	}
	if cnt == 0 {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	permsJSON, err := json.Marshal(req.Permissions)
	if err != nil {
		return nil, err
	}
	_, err = dao.AdminRoles.Ctx(ctx).Where("id", req.ID).Data(g.Map{
		"name":        strings.TrimSpace(req.Name),
		"permissions": string(permsJSON),
		"updated_at":  time.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_ = auditLog(ctx, "role.update", fmt.Sprintf("role:%d", req.ID), req)
	return &v1.UpdateRoleRes{}, nil
}
