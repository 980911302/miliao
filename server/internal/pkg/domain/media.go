package domain

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"server/internal/consts"
	"server/internal/pkg/providers"
)

// VerifyOwnedSafeMedia confirms objectKey belongs to userID, contains no traversal,
// and was previously validated through media/complete (Redis marker or existing stored object).
func VerifyOwnedSafeMedia(ctx context.Context, userID int64, objectKey string) error {
	prefix := fmt.Sprintf("users/%d/", userID)
	if !strings.HasPrefix(objectKey, prefix) || strings.Contains(objectKey, "..") {
		return gerror.NewCode(consts.ErrNotResourceOwner)
	}
	v, err := g.Redis().Do(ctx, "GET", "miliao:media_safe:"+objectKey)
	if err != nil {
		return err
	}
	if !v.IsNil() && v.String() == "1" {
		return nil
	}
	storage, err := providers.NewStorage()
	if err != nil {
		return err
	}
	if _, _, err = storage.Stat(ctx, objectKey); err != nil {
		return gerror.NewCode(consts.ErrNotFound)
	}
	return nil
}

// PresignURL resolves a stored object key into a short-lived GET URL when storage is available.
func PresignURL(ctx context.Context, storage providers.ObjectStorage, objectKey string) string {
	if objectKey == "" {
		return ""
	}
	if strings.HasPrefix(objectKey, "http://") || strings.HasPrefix(objectKey, "https://") {
		return objectKey
	}
	if storage == nil {
		return objectKey
	}
	u, err := storage.PresignGet(ctx, objectKey)
	if err != nil {
		return objectKey
	}
	return u
}
