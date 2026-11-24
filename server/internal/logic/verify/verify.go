package verify

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"

	v1 "server/api/verify/v1"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/configcenter"
	"server/internal/model/entity"
	"server/internal/pkg/domain"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/service"
)

type sVerify struct{}

func init() { service.RegisterVerify(&sVerify{}) }

func readObjectBytes(ctx context.Context, storage providers.ObjectStorage, objectKey string) ([]byte, error) {
	rc, err := storage.Open(ctx, objectKey)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rc.Close() }()
	return io.ReadAll(io.LimitReader(rc, 20*1024*1024))
}

func (s *sVerify) Status(ctx context.Context, _ *v1.StatusReq) (*v1.StatusRes, error) {
	p := identity.From(ctx)
	var prof *entity.UserProfiles
	if err := dao.UserProfiles.Ctx(ctx).Where("user_id", p.ID).Scan(&prof); err != nil {
		return nil, err
	}
	if prof == nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	return &v1.StatusRes{
		RealPerson: prof.IsRealPersonVerified,
		Album:      prof.IsAlbumVerified,
		Video:      prof.IsVideoVerified,
	}, nil
}

func (s *sVerify) FaceQuality(ctx context.Context, req *v1.FaceQualityReq) (*v1.FaceQualityRes, error) {
	uid := identity.From(ctx).ID
	if err := domain.VerifyOwnedSafeMedia(ctx, uid, req.AvatarKey); err != nil {
		return nil, err
	}
	storage, err := providers.NewStorage()
	if err != nil {
		return nil, err
	}
	face, err := providers.NewFaceVerifier()
	if err != nil {
		return nil, err
	}
	data, err := readObjectBytes(ctx, storage, req.AvatarKey)
	if err != nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	passed, reason, err := face.CheckFaceQuality(ctx, data)
	if err != nil {
		return nil, err
	}
	return &v1.FaceQualityRes{Passed: passed, Reason: reason}, nil
}

func (s *sVerify) LivenessSession(ctx context.Context, _ *v1.LivenessSessionReq) (*v1.LivenessSessionRes, error) {
	uid := identity.From(ctx).ID
	var prof *entity.UserProfiles
	if err := dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&prof); err != nil {
		return nil, err
	}
	if prof == nil || prof.Avatar == "" {
		return nil, gerror.NewCode(consts.ErrFaceNotDetected)
	}
	face, err := providers.NewFaceVerifier()
	if err != nil {
		return nil, err
	}
	sdkToken, err := face.CreateLivenessSession(ctx, uid)
	if err != nil {
		return nil, err
	}
	sessionID := uuid.NewString()
	exp := time.Now().Add(5 * time.Minute).Unix()
	raw, _ := json.Marshal(map[string]any{"userId": uid, "sdkToken": sdkToken, "expiresAt": exp})
	if _, err = g.Redis().Do(ctx, "SET", "miliao:liveness:"+sessionID, string(raw), "EX", 300); err != nil {
		return nil, err
	}
	return &v1.LivenessSessionRes{SessionID: sessionID, SDKToken: sdkToken, ExpiresAt: exp}, nil
}

func (s *sVerify) RealPerson(ctx context.Context, req *v1.RealPersonReq) (*v1.RealPersonRes, error) {
	uid := identity.From(ctx).ID
	sessVal, err := g.Redis().Do(ctx, "GET", "miliao:liveness:"+req.SessionID)
	if err != nil {
		return nil, err
	}
	if sessVal.IsNil() {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	var sess struct {
		UserID int64 `json:"userId"`
	}
	if err = json.Unmarshal(sessVal.Bytes(), &sess); err != nil || sess.UserID != uid {
		return nil, gerror.NewCode(consts.ErrForbidden)
	}
	if err = domain.VerifyOwnedSafeMedia(ctx, uid, req.EvidenceKey); err != nil {
		return nil, err
	}

	var prof *entity.UserProfiles
	if err = dao.UserProfiles.Ctx(ctx).Where("user_id", uid).Scan(&prof); err != nil {
		return nil, err
	}
	if prof == nil || prof.Avatar == "" {
		return nil, gerror.NewCode(consts.ErrFaceNotDetected)
	}

	storage, err := providers.NewStorage()
	if err != nil {
		return nil, err
	}
	face, err := providers.NewFaceVerifier()
	if err != nil {
		return nil, err
	}
	avatarBytes, err := readObjectBytes(ctx, storage, prof.Avatar)
	if err != nil {
		return nil, gerror.NewCode(consts.ErrFaceNotDetected)
	}
	passed, _, err := face.CheckFaceQuality(ctx, avatarBytes)
	if err != nil {
		return nil, err
	}
	if !passed {
		return nil, gerror.NewCode(consts.ErrFaceNotDetected)
	}
	evidenceBytes, err := readObjectBytes(ctx, storage, req.EvidenceKey)
	if err != nil {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	score, providerRef, err := face.VerifyLivenessAndCompare(ctx, req.SessionID, avatarBytes, evidenceBytes)
	if err != nil {
		return nil, err
	}
	threshold, err := configcenter.Decode[float64](ctx, "app.user.score")
	if err != nil {
		return nil, err
	}
	verified := score >= threshold
	_, _ = g.Redis().Do(ctx, "DEL", "miliao:liveness:"+req.SessionID)

	err = g.DB().Transaction(ctx, func(txCtx context.Context, tx gdb.TX) error {
		status := "rejected"
		reason := "相似度未达要求"
		if verified {
			status = "approved"
			reason = ""
			if _, e := dao.UserProfiles.Ctx(txCtx).Where("user_id", uid).Data(g.Map{
				"is_real_person_verified": true,
				"updated_at":              time.Now(),
			}).Update(); e != nil {
				return e
			}
		}
		_, e := dao.UserVerifications.Ctx(txCtx).Data(g.Map{
			"user_id":            uid,
			"kind":               "real_person",
			"status":             status,
			"provider_reference": providerRef,
			"evidence_key":       req.EvidenceKey,
			"score":              score,
			"reason":             reason,
		}).Insert()
		return e
	})
	if err != nil {
		return nil, err
	}
	return &v1.RealPersonRes{Verified: verified, Score: score}, nil
}
