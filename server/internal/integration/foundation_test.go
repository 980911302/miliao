package integration_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"server/internal/cmd"
	"server/internal/consts"
	"server/internal/dao"
	_ "server/internal/logic"
	"server/internal/logic/access"
	"server/internal/logic/configcenter"
	"server/internal/pkg/identity"
	"server/internal/pkg/providers"
	"server/internal/pkg/security"
)

type envelope struct {
	Code      int             `json:"code"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
	RequestID string          `json:"requestId"`
}

func randomSecret(t *testing.T) string {
	t.Helper()
	b := make([]byte, 32)
	_, e := rand.Read(b)
	require.NoError(t, e)
	return hex.EncodeToString(b)
}
func TestFoundationHTTP(t *testing.T) {
	if os.Getenv("GF_DATABASE_DEFAULT_LINK") == "" {
		t.Skip("run make integration or make check with deploy/.env")
	}
	ctx := context.Background()
	t.Setenv("APP_JWT_SECRET", randomSecret(t))
	t.Setenv("ADMIN_JWT_SECRET", randomSecret(t))
	t.Setenv("SMS_PROVIDER", "local")
	t.Setenv("MODERATION_PROVIDER", "sandbox")
	require.NoError(t, g.DB().PingMaster())
	version, e := g.DB().GetValue(ctx, "SHOW server_version")
	require.NoError(t, e)
	require.True(t, strings.HasPrefix(version.String(), "16."))
	info, e := g.Redis().Do(ctx, "INFO", "server")
	require.NoError(t, e)
	require.Contains(t, info.String(), "redis_version:7.")
	storage, e := providers.NewStorage()
	require.NoError(t, e)
	exists, e := storage.Client.BucketExists(ctx, storage.Bucket)
	require.NoError(t, e)
	if !exists {
		require.NoError(t, storage.Client.MakeBucket(ctx, storage.Bucket, minio.MakeBucketOptions{}))
	}
	hash, e := bcrypt.GenerateFromPassword([]byte("test-pass-019"), bcrypt.MinCost)
	require.NoError(t, e)
	suffix := strconv.FormatInt(time.Now().UnixNano(), 10)
	role, e := dao.AdminRoles.Ctx(ctx).Data(g.Map{"name": "integration-" + suffix, "permissions": `["GET /admin/v1/configs","PUT /admin/v1/configs/{key}"]`}).InsertAndGetId()
	require.NoError(t, e)
	adminID, e := dao.AdminUsers.Ctx(ctx).Data(g.Map{"username": "admin-" + suffix, "password_hash": string(hash), "role_id": role}).InsertAndGetId()
	require.NoError(t, e)
	userID, e := dao.Users.Ctx(ctx).Data(g.Map{"phone": "139" + suffix[len(suffix)-8:], "password_hash": string(hash)}).InsertAndGetId()
	require.NoError(t, e)
	_, e = dao.UserProfiles.Ctx(ctx).Data(g.Map{"user_id": userID}).Insert()
	require.NoError(t, e)
	device := "it-device-" + suffix
	t.Cleanup(func() {
		_, _ = dao.AdminAuditLogs.Ctx(ctx).Where("admin_id", adminID).Delete()
		_, _ = dao.SysConfigs.Ctx(ctx).Where("updated_by", adminID).Data(g.Map{"updated_by": nil}).Update()
		_, _ = dao.BannedDevices.Ctx(ctx).Where("device_id", device).Delete()
		_, _ = dao.UserDevices.Ctx(ctx).Where("user_id", userID).Delete()
		_, _ = dao.UserProfiles.Ctx(ctx).Where("user_id", userID).Delete()
		_, _ = dao.Users.Ctx(ctx).Where("id", userID).Delete()
		_, _ = dao.AdminUsers.Ctx(ctx).Where("id", adminID).Delete()
		_, _ = dao.AdminRoles.Ctx(ctx).Where("id", role).Delete()
		_, _ = g.Redis().Do(ctx, "DEL", "miliao:token_version:app:"+strconv.FormatInt(userID, 10), "miliao:token_version:admin:"+strconv.FormatInt(adminID, 10))
	})
	appToken, _, e := security.Issue(identity.Principal{ID: userID, Audience: "app", TokenVersion: 1, DeviceID: device})
	require.NoError(t, e)
	s := cmd.NewServer("foundation-" + suffix)
	s.SetPort(0)
	s.SetDumpRouterMap(false)
	s.SetAccessLogEnabled(false)
	s.SetErrorLogEnabled(false)
	require.NoError(t, s.Start())
	defer func() { require.NoError(t, s.Shutdown()) }()
	cmd.FinalizeOpenAPI(s.GetOpenApi())
	base := fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort())
	client := &http.Client{Timeout: 10 * time.Second}
	call := func(method, path, token string, body any) envelope {
		var reader io.Reader
		if body != nil {
			b, e := json.Marshal(body)
			require.NoError(t, e)
			reader = bytes.NewReader(b)
		}
		req, e := http.NewRequestWithContext(ctx, method, base+path, reader)
		require.NoError(t, e)
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, e := client.Do(req)
		require.NoError(t, e)
		defer func() { require.NoError(t, resp.Body.Close()) }()
		raw, e := io.ReadAll(resp.Body)
		require.NoError(t, e)
		var out envelope
		require.NoError(t, json.Unmarshal(raw, &out), string(raw))
		require.NotEmpty(t, out.RequestID)
		return out
	}
	login := call("POST", "/admin/v1/public/login", "", g.Map{"username": "admin-" + suffix, "password": "test-pass-019"})
	require.Equal(t, 0, login.Code, login.Message)
	var adminLogin struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(login.Data, &adminLogin))
	adminToken := adminLogin.Token
	require.NotEmpty(t, adminToken)
	require.Equal(t, consts.ErrUnauthorized.Code(), call("GET", "/admin/v1/configs", appToken, nil).Code)
	require.Equal(t, consts.ErrUnauthorized.Code(), call("GET", "/app/v1/user/me", adminToken, nil).Code)
	require.Equal(t, consts.ErrUnauthorized.Code(), call("GET", "/admin/v1/configs", "", nil).Code)
	require.Equal(t, consts.ErrAdminForbidden.Code(), call("GET", "/admin/v1/users", adminToken, nil).Code)
	configs := call("GET", "/admin/v1/configs", adminToken, nil)
	require.Equal(t, 0, configs.Code, configs.Message)
	// Restore values after the test; writes intentionally advance revisions.
	originals := map[string]json.RawMessage{}
	for _, key := range []string{"app.notice", "app.keywordFiltering", "app.user.occupation", "app.harmonyAliPay"} {
		v, e := configcenter.Get(ctx, key)
		require.NoError(t, e)
		originals[key] = v
	}
	adminCtx := identity.With(ctx, identity.Principal{ID: adminID, Audience: "admin"})
	defer func() {
		for key, raw := range originals {
			rev, e := dao.SysConfigs.Ctx(ctx).Where("key", key).Value("revision")
			require.NoError(t, e)
			_, e = configcenter.Update(adminCtx, key, raw, rev.Int64())
			require.NoError(t, e)
		}
	}()
	update := func(key string, value any) envelope {
		rev, e := dao.SysConfigs.Ctx(ctx).Where("key", key).Value("revision")
		require.NoError(t, e)
		return call("PUT", "/admin/v1/configs/"+key, adminToken, g.Map{"value": value, "revision": rev.Int64()})
	}
	updated := update("app.notice", "即时公告-"+suffix)
	require.Equal(t, 0, updated.Code, updated.Message)
	var entry struct {
		Entry struct {
			Revision int64 `json:"revision"`
		} `json:"entry"`
	}
	require.NoError(t, json.Unmarshal(updated.Data, &entry))
	stale := call("PUT", "/admin/v1/configs/app.notice", adminToken, g.Map{"value": "过期修改", "revision": entry.Entry.Revision - 1})
	require.Equal(t, consts.ErrConfigConflict.Code(), stale.Code, stale.Message)
	boot := call("GET", "/app/v1/public/bootstrap", "", nil)
	require.Equal(t, 0, boot.Code, boot.Message)
	require.Contains(t, string(boot.Data), "即时公告-"+suffix)
	require.NotContains(t, string(boot.Data), "smsTemplate")
	require.Equal(t, consts.ErrInvalidParam.Code(), update("app.videoFileSize", -1).Code)
	require.Equal(t, 0, update("app.keywordFiltering", "敏感词,感词库").Code)
	filtered, e := configcenter.FilterText(ctx, "敏感词库")
	require.NoError(t, e)
	require.Equal(t, "****", filtered)
	require.Equal(t, 0, update("app.user.occupation", []string{"测试职业"}).Code)
	require.Equal(t, 0, update("app.harmonyAliPay", true).Code)
	boot = call("GET", "/app/v1/public/bootstrap", "", nil)
	require.Contains(t, string(boot.Data), `"payChannel":"alipay"`)
	require.Contains(t, string(boot.Data), "测试职业")
	// Cache loss and a stale old-revision cache entry must never revert the switch.
	_, e = g.Redis().Do(ctx, "SET", "miliao:config:app.notice:1", `"stale"`, "EX", 60)
	require.NoError(t, e)
	current, e := configcenter.Decode[string](ctx, "app.notice")
	require.NoError(t, e)
	require.Equal(t, "即时公告-"+suffix, current)
	t.Run("real MinIO direct upload and ownership", func(t *testing.T) {
		img := image.NewRGBA(image.Rect(0, 0, 4, 4))
		img.Set(1, 1, color.RGBA{R: 255, A: 255})
		var b bytes.Buffer
		require.NoError(t, png.Encode(&b, img))
		sign := call("POST", "/app/v1/media/presign", appToken, g.Map{"purpose": "photo", "contentType": "image/png", "sizeBytes": b.Len()})
		require.Equal(t, 0, sign.Code, sign.Message)
		var presigned struct {
			ObjectKey string `json:"objectKey"`
			UploadURL string `json:"uploadUrl"`
		}
		require.NoError(t, json.Unmarshal(sign.Data, &presigned))
		defer func() {
			_ = storage.Client.RemoveObject(ctx, storage.Bucket, presigned.ObjectKey, minio.RemoveObjectOptions{})
		}()
		req, e := http.NewRequestWithContext(ctx, "PUT", presigned.UploadURL, bytes.NewReader(b.Bytes()))
		require.NoError(t, e)
		req.Header.Set("Content-Type", "image/png")
		resp, e := client.Do(req)
		require.NoError(t, e)
		_, e = io.Copy(io.Discard, resp.Body)
		require.NoError(t, e)
		require.NoError(t, resp.Body.Close())
		require.Equal(t, 200, resp.StatusCode)
		done := call("POST", "/app/v1/media/complete", appToken, g.Map{"objectKey": presigned.ObjectKey})
		require.Equal(t, 0, done.Code, done.Message)
		require.Contains(t, string(done.Data), `"safe":true`)
		var completed struct {
			ObjectKey string `json:"objectKey"`
			URL       string `json:"url"`
		}
		require.NoError(t, json.Unmarshal(done.Data, &completed))
		require.NotEqual(t, presigned.ObjectKey, completed.ObjectKey)
		defer func() {
			_ = storage.Client.RemoveObject(ctx, storage.Bucket, completed.ObjectKey, minio.RemoveObjectOptions{})
		}()
		// Reusing a still-valid upload URL cannot change the approved media object.
		bad, e := http.NewRequestWithContext(ctx, "PUT", presigned.UploadURL, bytes.NewReader(bytes.Repeat([]byte("x"), b.Len())))
		require.NoError(t, e)
		bad.Header.Set("Content-Type", "image/png")
		overwritten, e := client.Do(bad)
		require.NoError(t, e)
		require.NoError(t, overwritten.Body.Close())
		downloaded, e := client.Get(completed.URL)
		require.NoError(t, e)
		got, e := io.ReadAll(downloaded.Body)
		require.NoError(t, e)
		require.NoError(t, downloaded.Body.Close())
		require.Equal(t, b.Bytes(), got)
		forbidden := call("POST", "/app/v1/media/complete", appToken, g.Map{"objectKey": "users/999999/photo/wrong.png"})
		require.Equal(t, consts.ErrNotResourceOwner.Code(), forbidden.Code)
	})
	t.Run("SMS local provider", func(t *testing.T) {
		phone := "139" + suffix[len(suffix)-8:]
		out := call("POST", "/app/v1/public/auth/sms", "", g.Map{"phone": phone, "purpose": "register", "deviceId": device})
		require.Equal(t, 0, out.Code, out.Message)
		code, e := g.Redis().Do(ctx, "GET", "miliao:local_sms:"+phone)
		require.NoError(t, e)
		require.Len(t, code.String(), 4)
		require.NotContains(t, string(out.Data), code.String())
		require.Equal(t, consts.ErrTooManyRequests.Code(), call("POST", "/app/v1/public/auth/sms", "", g.Map{"phone": phone, "purpose": "register", "deviceId": device}).Code)
		_, _ = g.Redis().Do(ctx, "DEL", "miliao:local_sms:"+phone, "miliao:sms:register:"+phone, "miliao:sms_rate:"+phone)
	})
	// Every declared private Admin operation must reject an App JWT before business validation.
	for path, item := range s.GetOpenApi().Paths {
		if !strings.HasPrefix(path, "/admin/v1/") || path == "/admin/v1/public/login" {
			continue
		}
		actual := path
		for _, param := range []string{"userId", "id", "deviceId", "tier", "key"} {
			actual = strings.ReplaceAll(actual, "{"+param+"}", "1")
		}
		methods := map[string]bool{"GET": item.Get != nil, "POST": item.Post != nil, "PUT": item.Put != nil, "DELETE": item.Delete != nil}
		for method, present := range methods {
			if present {
				require.Equal(t, consts.ErrUnauthorized.Code(), call(method, actual, appToken, g.Map{}).Code, method+" "+path)
			}
		}
	}
	// Invalid callback payloads must receive the exact plain-text failure acknowledgment.
	callback, e := http.NewRequestWithContext(ctx, "POST", base+"/callback/v1/alipay", strings.NewReader("sign=invalid"))
	require.NoError(t, e)
	callback.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	callbackResponse, e := client.Do(callback)
	require.NoError(t, e)
	callbackBody, e := io.ReadAll(callbackResponse.Body)
	require.NoError(t, e)
	require.NoError(t, callbackResponse.Body.Close())
	require.Equal(t, "fail", string(callbackBody))
	// Live role edits revoke privileges without changing the token.
	_, e = dao.AdminRoles.Ctx(ctx).Where("id", role).Data(g.Map{"permissions": `[]`}).Update()
	require.NoError(t, e)
	require.Equal(t, consts.ErrAdminForbidden.Code(), call("GET", "/admin/v1/configs", adminToken, nil).Code)
	// Banning a device blocks both public login and existing App JWTs immediately.
	_, e = dao.BannedDevices.Ctx(ctx).Data(g.Map{"device_id": device, "reason": "integration"}).Insert()
	require.NoError(t, e)
	require.Equal(t, consts.ErrDeviceBanned.Code(), call("GET", "/app/v1/user/me", appToken, nil).Code)
	require.Equal(t, consts.ErrDeviceBanned.Code(), call("POST", "/app/v1/public/auth/login", "", g.Map{"phone": "13812345678", "password": "test-pass-019", "deviceId": device, "agreeTerms": true}).Code)
	_, e = dao.BannedDevices.Ctx(ctx).Where("device_id", device).Delete()
	require.NoError(t, e)
	_, e = dao.Users.Ctx(ctx).Where("id", userID).Increment("token_version", 1)
	require.NoError(t, e)
	require.Equal(t, consts.ErrUnauthorized.Code(), call("GET", "/app/v1/user/me", appToken, nil).Code)
}

func TestVideoFrameWithRealFFmpeg(t *testing.T) {
	binary := os.Getenv("FFMPEG_BIN")
	if binary == "" {
		binary = "ffmpeg"
	}
	if _, e := exec.LookPath(binary); e != nil {
		t.Fatal("ffmpeg is required for the frame-extraction integration test; set FFMPEG_BIN")
	}
	file := t.TempDir() + "/clip.mp4"
	command := exec.Command(binary, "-v", "error", "-f", "lavfi", "-i", "color=c=blue:s=128x128:d=1", "-c:v", "mpeg4", "-y", file)
	require.NoError(t, command.Run())
	video, e := os.ReadFile(file)
	require.NoError(t, e)
	cover, e := (providers.FFmpeg{}).Extract(context.Background(), video)
	require.NoError(t, e)
	require.Equal(t, "image/jpeg", http.DetectContentType(cover))
}

func TestInitializeAdmin(t *testing.T) {
	if os.Getenv("GF_DATABASE_DEFAULT_LINK") == "" {
		t.Skip("run make check")
	}
	ctx := context.Background()
	name := "it-admin-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	require.NoError(t, access.InitializeAdmin(ctx, name, "bootstrap-test-pass"))
	row, e := dao.AdminUsers.Ctx(ctx).Where("username", name).One()
	require.NoError(t, e)
	require.NotEmpty(t, row)
	t.Cleanup(func() {
		_, _ = dao.AdminUsers.Ctx(ctx).Where("username", name).Delete()
		_, _ = dao.AdminRoles.Ctx(ctx).Where("name", "bootstrap-"+name).Delete()
	})
	require.NoError(t, bcrypt.CompareHashAndPassword([]byte(row["password_hash"].String()), []byte("bootstrap-test-pass")))
	require.Error(t, access.InitializeAdmin(ctx, name, "another-test-pass"))
	count, e := dao.AdminRoles.Ctx(ctx).Where("name", "bootstrap-"+name).Count()
	require.NoError(t, e)
	require.Equal(t, 1, count)
	require.Error(t, access.InitializeAdmin(ctx, "bad", "short"))
}
