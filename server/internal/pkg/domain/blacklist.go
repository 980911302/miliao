package domain

import (
	"context"

	"server/internal/dao"
)

// IsBlockedEitherWay checks both directions of blacklist between userA and userB.
func IsBlockedEitherWay(ctx context.Context, userA, userB int64) (blockedByA, blockedByB bool, err error) {
	if userA <= 0 || userB <= 0 || userA == userB {
		return false, false, nil
	}
	n1, err := dao.Blacklist.Ctx(ctx).Where("user_id", userA).Where("target_user_id", userB).Count()
	if err != nil {
		return false, false, err
	}
	n2, err := dao.Blacklist.Ctx(ctx).Where("user_id", userB).Where("target_user_id", userA).Count()
	if err != nil {
		return false, false, err
	}
	return n1 > 0, n2 > 0, nil
}

// BlockedTargetIDs returns all target_user_id values blocked by viewerID.
func BlockedTargetIDs(ctx context.Context, viewerID int64) ([]int64, error) {
	if viewerID <= 0 {
		return nil, nil
	}
	vals, err := dao.Blacklist.Ctx(ctx).Where("user_id", viewerID).Array("target_user_id")
	if err != nil {
		return nil, err
	}
	out := make([]int64, 0, len(vals))
	for _, v := range vals {
		if id := v.Int64(); id > 0 {
			out = append(out, id)
		}
	}
	return out, nil
}
