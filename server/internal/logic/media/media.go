package media

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"
	"io"
	"net/http"
	v1 "server/api/media/v1"
	"server/internal/consts"
	"server/internal/logic/configcenter"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/service"
	"strings"
	"time"
)

type sMedia struct{}

func init() { service.RegisterMedia(&sMedia{}) }

type pendingUpload struct {
	Size        int64  `json:"size"`
	ContentType string `json:"contentType"`
}

func (s *sMedia) Presign(ctx context.Context, req *v1.PresignReq) (*v1.PresignRes, error) {
	max := int64(10 * 1024 * 1024)
	if req.ContentType == "video/mp4" {
		n, e := configcenter.Decode[int64](ctx, "app.videoFileSize")
		if e != nil {
			return nil, e
		}
		max = n * 1024 * 1024
	}
	if req.SizeBytes > max {
		return nil, gerror.NewCode(consts.ErrVideoSizeExceeded)
	}
	if req.ContentType == "video/mp4" && req.Purpose != "video" && req.Purpose != "moment" {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	ext := ".jpg"
	if req.ContentType == "image/png" {
		ext = ".png"
	}
	if req.ContentType == "video/mp4" {
		ext = ".mp4"
	}
	key := fmt.Sprintf("uploads/users/%d/%s/%s%s", identity.From(ctx).ID, req.Purpose, uuid.NewString(), ext)
	storage, e := providers.NewStorage()
	if e != nil {
		return nil, e
	}
	u, e := storage.PresignPut(ctx, key, req.ContentType, req.SizeBytes)
	if e != nil {
		return nil, e
	}
	raw, e := json.Marshal(pendingUpload{req.SizeBytes, req.ContentType})
	if e != nil {
		return nil, e
	}
	if _, e = g.Redis().Do(ctx, "SET", "miliao:upload:"+key, string(raw), "EX", 900); e != nil {
		return nil, e
	}
	return &v1.PresignRes{ObjectKey: key, UploadURL: u, Headers: map[string]string{"Content-Type": req.ContentType}, ExpiresAt: time.Now().Add(5 * time.Minute).Unix()}, nil
}
func (s *sMedia) Complete(ctx context.Context, req *v1.CompleteReq) (*v1.CompleteRes, error) {
	prefix := fmt.Sprintf("uploads/users/%d/", identity.From(ctx).ID)
	if !strings.HasPrefix(req.ObjectKey, prefix) || strings.Contains(req.ObjectKey, "..") {
		return nil, gerror.NewCode(consts.ErrNotResourceOwner)
	}
	value, e := g.Redis().Do(ctx, "GET", "miliao:upload:"+req.ObjectKey)
	if e != nil {
		return nil, e
	}
	if value.IsNil() {
		return nil, gerror.NewCode(consts.ErrNotFound)
	}
	var meta pendingUpload
	if e = json.Unmarshal(value.Bytes(), &meta); e != nil {
		return nil, e
	}
	storage, e := providers.NewStorage()
	if e != nil {
		return nil, e
	}
	size, ct, e := storage.Stat(ctx, req.ObjectKey)
	if e != nil {
		return nil, e
	}
	if size != meta.Size || ct != meta.ContentType || size > 1024*1024*1024 {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	source, e := storage.Open(ctx, req.ObjectKey)
	if e != nil {
		return nil, e
	}
	defer func() { _ = source.Close() }()
	data, e := io.ReadAll(io.LimitReader(source, size+1))
	if e != nil {
		return nil, e
	}
	if int64(len(data)) != size {
		return nil, gerror.NewCode(consts.ErrInvalidParam)
	}
	finalKey := strings.TrimPrefix(req.ObjectKey, "uploads/")
	finalKey = finalKey[:strings.LastIndex(finalKey, "/")+1] + uuid.NewString() + finalKey[strings.LastIndex(finalKey, "."):]
	image := data
	cover := ""
	if ct == "video/mp4" {
		image, e = (providers.FFmpeg{}).Extract(ctx, data)
		if e != nil {
			return nil, e
		}
		cover = finalKey + ".cover.jpg"
	} else if http.DetectContentType(data) != ct {
		return nil, gerror.NewCode(consts.ErrImageUnsafe)
	}
	moderation, e := providers.NewModeration()
	if e != nil {
		return nil, e
	}
	safe, e := moderation.CheckImage(ctx, image)
	if e != nil {
		return nil, e
	}
	if !safe {
		return nil, gerror.NewCode(consts.ErrImageUnsafe)
	}
	if cover != "" {
		if e = storage.Put(ctx, cover, bytes.NewReader(image), int64(len(image)), "image/jpeg"); e != nil {
			return nil, e
		}
	}
	if e = storage.Put(ctx, finalKey, bytes.NewReader(data), int64(len(data)), ct); e != nil {
		return nil, e
	}
	u, e := storage.PresignGet(ctx, finalKey)
	if e != nil {
		return nil, e
	}
	_, e = g.Redis().Do(ctx, "SET", "miliao:media_safe:"+finalKey, "1", "EX", 86400)
	if e != nil {
		return nil, e
	}
	return &v1.CompleteRes{ObjectKey: finalKey, URL: u, CoverKey: cover, Safe: true}, nil
}
