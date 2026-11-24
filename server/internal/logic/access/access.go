package access

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/crypto/bcrypt"

	"server/internal/consts"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/pkg/security"
)

// Authenticate checks authoritative account state on every request. Redis stores
// the current token version; database checks also make revocation safe on cache loss.
func Authenticate(ctx context.Context, raw, aud, permission string) (identity.Principal, error) {
	p, err := security.Parse(raw, aud)
	if err != nil {
		return p, err
	}
	var status string
	var version int
	if aud == "app" {
		var u *entity.Users
		if err = dao.Users.Ctx(ctx).Where("id", p.ID).Scan(&u); err != nil {
			return p, err
		}
		if u == nil {
			return p, gerror.NewCode(consts.ErrUnauthorized)
		}
		status, version = u.Status, u.TokenVersion
		if p.DeviceID == "" {
			return p, gerror.NewCode(consts.ErrUnauthorized)
		}
		n, e := dao.BannedDevices.Ctx(ctx).Where("device_id", p.DeviceID).Count()
		if e != nil {
			return p, e
		}
		if n > 0 {
			return p, gerror.NewCode(consts.ErrDeviceBanned)
		}
	} else {
		var u *entity.AdminUsers
		if err = dao.AdminUsers.Ctx(ctx).Where("id", p.ID).Scan(&u); err != nil {
			return p, err
		}
		if u == nil {
			return p, gerror.NewCode(consts.ErrUnauthorized)
		}
		status, version = u.Status, u.TokenVersion
		role, e := dao.AdminRoles.Ctx(ctx).Where("id", u.RoleId).One()
		if e != nil {
			return p, e
		}
		if err = json.Unmarshal([]byte(role["permissions"].String()), &p.Permissions); err != nil {
			return p, gerror.NewCode(consts.ErrAdminForbidden)
		}
		allowed := permission == "GET /admin/v1/me" || permission == "POST /admin/v1/logout"
		for _, v := range p.Permissions {
			if v == "*" || v == permission {
				allowed = true
			}
		}
		if !allowed {
			return p, gerror.NewCode(consts.ErrAdminForbidden)
		}
	}
	if status != "active" {
		return p, gerror.NewCode(consts.ErrAccountDisabled)
	}
	if version != p.TokenVersion {
		return p, gerror.NewCode(consts.ErrUnauthorized)
	}
	k := "miliao:token_version:" + aud + ":" + strconv.FormatInt(p.ID, 10)
	cached, e := g.Redis().Do(ctx, "GET", k)
	if e != nil {
		return p, e
	}
	if !cached.IsNil() && cached.Int() > p.TokenVersion {
		return p, gerror.NewCode(consts.ErrUnauthorized)
	}
	if _, e = g.Redis().Do(ctx, "SET", k, version, "EX", 7200); e != nil {
		return p, e
	}
	return p, nil
}

// TouchAppActivity records throttled user presence, last_active_at, IP and IP region.
func TouchAppActivity(ctx context.Context, userID int64, ip string) {
	if userID <= 0 {
		return
	}
	idStr := strconv.FormatInt(userID, 10)
	_, _ = g.Redis().Do(ctx, "SET", "miliao:online:"+idStr, "1", "EX", 300)
	lock, err := g.Redis().Do(ctx, "SET", "miliao:active_touch:"+idStr, "1", "NX", "EX", 60)
	if err != nil || lock.IsNil() {
		return
	}
	data := g.Map{"last_active_at": time.Now()}
	if ip != "" {
		data["last_ip"] = ip
		if region, e := providers.NewIPGeo().Lookup(ctx, ip); e == nil && region != "" {
			data["ip_region"] = region
		}
	}
	_, _ = dao.Users.Ctx(ctx).Where("id", userID).Data(data).Update()
}

func PublicGuard(ctx context.Context, device, ip string) error {
	if device != "" {
		n, e := dao.BannedDevices.Ctx(ctx).Where("device_id", device).Count()
		if e != nil {
			return e
		}
		if n > 0 {
			return gerror.NewCode(consts.ErrDeviceBanned)
		}
	}
	// Fixed minute window with expiry set atomically, keyed by peer IP.
	script := `local n=redis.call('INCR',KEYS[1]); if n==1 then redis.call('EXPIRE',KEYS[1],60) end; return n`
	n, e := g.Redis().Do(ctx, "EVAL", script, 1, "miliao:public_rate:"+strings.ReplaceAll(ip, ":", "_"))
	if e != nil {
		return e
	}
	if n.Int() > 120 {
		return gerror.NewCode(consts.ErrTooManyRequests)
	}
	return nil
}

// InitializeAdmin is an explicit CLI-only provisioning operation. It creates no
// default passwords and refuses to overwrite an existing administrator.
func InitializeAdmin(ctx context.Context, username, password string) error {
	if len(username) < 3 || len(username) > 64 || len(password) < 10 || len(password) > 72 {
		return gerror.NewCode(consts.ErrInvalidParam)
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if e != nil {
		return e
	}
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		count, e := dao.AdminUsers.Ctx(ctx).Where("username", username).Count()
		if e != nil {
			return e
		}
		if count > 0 {
			return gerror.NewCode(consts.ErrInvalidParam)
		}
		role, e := dao.AdminRoles.Ctx(ctx).Data(g.Map{"name": "bootstrap-" + username, "permissions": `["*"]`}).InsertAndGetId()
		if e != nil {
			return e
		}
		_, e = dao.AdminUsers.Ctx(ctx).Data(g.Map{"username": username, "password_hash": string(hash), "role_id": role}).Insert()
		return e
	})
}
