package integration_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gorilla/websocket"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	v1im "server/api/im/v1"
	"server/internal/cmd"
	"server/internal/consts"
	"server/internal/dao"
	imlogic "server/internal/logic/im"
	userlogic "server/internal/logic/user"
	"server/internal/pkg/providers"
)

type apiClient struct {
	t    *testing.T
	base string
	http *http.Client
}

func (c *apiClient) call(method, path, token string, body any) envelope {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(c.t, err)
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, c.base+path, reader)
	require.NoError(c.t, err)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.http.Do(req)
	require.NoError(c.t, err)
	defer func() { require.NoError(c.t, resp.Body.Close()) }()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(c.t, err)
	var out envelope
	require.NoError(c.t, json.Unmarshal(raw, &out), "raw=%s", string(raw))
	require.NotEmpty(c.t, out.RequestID)
	return out
}

func encodePNG(t *testing.T, marker []byte) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(1, 1, color.RGBA{R: 120, G: 200, B: 80, A: 255})
	var b bytes.Buffer
	require.NoError(t, png.Encode(&b, img))
	if len(marker) > 0 {
		b.Write(marker)
	}
	return b.Bytes()
}

func uploadSampleMedia(t *testing.T, c *apiClient, storage *providers.MinIO, token, purpose, contentType string, payload []byte, cleanKeys *[]string) string {
	t.Helper()
	sign := c.call("POST", "/app/v1/media/presign", token, g.Map{
		"purpose":     purpose,
		"contentType": contentType,
		"sizeBytes":   len(payload),
	})
	require.Equal(t, 0, sign.Code, sign.Message)
	var pre struct {
		ObjectKey string `json:"objectKey"`
		UploadURL string `json:"uploadUrl"`
	}
	require.NoError(t, json.Unmarshal(sign.Data, &pre))
	*cleanKeys = append(*cleanKeys, pre.ObjectKey)

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPut, pre.UploadURL, bytes.NewReader(payload))
	require.NoError(t, err)
	req.Header.Set("Content-Type", contentType)
	resp, err := c.http.Do(req)
	require.NoError(t, err)
	_, _ = io.Copy(io.Discard, resp.Body)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, http.StatusOK, resp.StatusCode)

	comp := c.call("POST", "/app/v1/media/complete", token, g.Map{"objectKey": pre.ObjectKey})
	require.Equal(t, 0, comp.Code, comp.Message)
	var done struct {
		ObjectKey string `json:"objectKey"`
		CoverKey  string `json:"coverKey"`
	}
	require.NoError(t, json.Unmarshal(comp.Data, &done))
	*cleanKeys = append(*cleanKeys, done.ObjectKey)
	if done.CoverKey != "" {
		*cleanKeys = append(*cleanKeys, done.CoverKey)
	}
	_ = storage
	return done.ObjectKey
}

func generateTestVideoBytes(t *testing.T) []byte {
	t.Helper()
	bin := os.Getenv("FFMPEG_BIN")
	if bin == "" {
		bin = "ffmpeg"
	}
	file := t.TempDir() + "/sample.mp4"
	command := exec.Command(bin, "-v", "error", "-f", "lavfi", "-i", "color=c=red:s=64x64:d=1", "-c:v", "mpeg4", "-y", file)
	require.NoError(t, command.Run())
	raw, err := os.ReadFile(file)
	require.NoError(t, err)
	return raw
}

func TestEndToEndBusinessFlows(t *testing.T) {
	if os.Getenv("GF_DATABASE_DEFAULT_LINK") == "" {
		t.Skip("run make integration or make check with deploy/.env")
	}
	ctx := context.Background()

	// Setup ephemeral RSA2 keys for Huawei IAP & Alipay
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	privPEM := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsaKey)}))
	pubDER, err := x509.MarshalPKIXPublicKey(&rsaKey.PublicKey)
	require.NoError(t, err)
	pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))

	t.Setenv("APP_JWT_SECRET", randomSecret(t))
	t.Setenv("ADMIN_JWT_SECRET", randomSecret(t))
	t.Setenv("SMS_PROVIDER", "local")
	t.Setenv("MODERATION_PROVIDER", "sandbox")
	t.Setenv("FACE_PROVIDER", "sandbox")
	t.Setenv("MAP_PROVIDER", "sandbox")
	t.Setenv("PUSH_PROVIDER", "local")
	t.Setenv("ALIPAY_APP_ID", "2026000100020003")
	t.Setenv("ALIPAY_PRIVATE_KEY", privPEM)
	t.Setenv("ALIPAY_PUBLIC_KEY", pubPEM)
	t.Setenv("ALIPAY_NOTIFY_URL", "https://example.com/callback/v1/alipay")
	t.Setenv("HUAWEI_APP_ID", "10086001")
	t.Setenv("HUAWEI_IAP_PUBLIC_KEY", pubPEM)

	storage, err := providers.NewStorage()
	require.NoError(t, err)
	exists, err := storage.Client.BucketExists(ctx, storage.Bucket)
	require.NoError(t, err)
	if !exists {
		require.NoError(t, storage.Client.MakeBucket(ctx, storage.Bucket, minio.MakeBucketOptions{}))
	}

	suffix := strconv.FormatInt(time.Now().UnixNano(), 10)
	tail8 := suffix[len(suffix)-8:]

	s := cmd.NewServer("biz-" + suffix)
	s.SetPort(0)
	s.SetDumpRouterMap(false)
	s.SetAccessLogEnabled(false)
	s.SetErrorLogEnabled(false)
	require.NoError(t, s.Start())
	defer func() { require.NoError(t, s.Shutdown()) }()

	base := fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort())
	wsBase := fmt.Sprintf("ws://127.0.0.1:%d", s.GetListenedPort())
	c := &apiClient{t: t, base: base, http: &http.Client{Timeout: 10 * time.Second}}
	var (
		userIDs       []int64
		adminIDs      []int64
		roleIDs       []int64
		productIDs    []int64
		orderNos      []string
		bannedDevices []string
		objectKeys    []string
		newsIDs       []int64
		redisKeys     []string
	)

	// Bootstrap super admin directly for test setup
	hash, err := bcrypt.GenerateFromPassword([]byte("admin-pass-123"), bcrypt.MinCost)
	require.NoError(t, err)
	roleID, err := dao.AdminRoles.Ctx(ctx).Data(g.Map{"name": "biz-role-" + suffix, "permissions": `["*"]`}).InsertAndGetId()
	require.NoError(t, err)
	roleIDs = append(roleIDs, roleID)
	adminID, err := dao.AdminUsers.Ctx(ctx).Data(g.Map{"username": "biz-admin-" + suffix, "password_hash": string(hash), "role_id": roleID}).InsertAndGetId()
	require.NoError(t, err)
	adminIDs = append(adminIDs, adminID)

	// Snapshot mutable sys_configs to restore cleanly
	savedConfigs := map[string]g.Map{}
	for _, k := range []string{"app.vxAuthority", "app.chatAuthority", "app.videoAuthority", "app.dynamicAuthority", "app.filterAuthority", "app.visitorAuthority", "app.harmonyAliPay", "app.payChannel", "app.keywordFiltering"} {
		row, e := dao.SysConfigs.Ctx(ctx).Where("key", k).One()
		require.NoError(t, e)
		savedConfigs[k] = row.Map()
	}
	var savedTiers []g.Map
	tierRows, err := dao.VipTierConfigs.Ctx(ctx).All()
	require.NoError(t, err)
	for _, tr := range tierRows {
		savedTiers = append(savedTiers, tr.Map())
	}

	t.Cleanup(func() {
		for _, k := range objectKeys {
			_ = storage.Client.RemoveObject(ctx, storage.Bucket, k, minio.RemoveObjectOptions{})
		}
		for _, rk := range redisKeys {
			_, _ = g.Redis().Do(ctx, "DEL", rk)
		}
		for k, m := range savedConfigs {
			_, _ = dao.SysConfigs.Ctx(ctx).Where("key", k).Data(g.Map{"value": m["value"], "revision": m["revision"], "updated_by": nil}).Update()
			_, _ = g.Redis().Do(ctx, "DEL", fmt.Sprintf("miliao:config:%s:%v", k, m["revision"]))
		}
		for _, tm := range savedTiers {
			_, _ = dao.VipTierConfigs.Ctx(ctx).Where("tier", tm["tier"]).Data(g.Map{
				"wechat_quota": tm["wechat_quota"], "chat_quota": tm["chat_quota"], "video_quota": tm["video_quota"],
			}).Update()
		}
		for _, nid := range newsIDs {
			_, _ = dao.TourismNews.Ctx(ctx).Where("id", nid).Delete()
		}
		for _, ono := range orderNos {
			_, _ = dao.Orders.Ctx(ctx).Where("order_no", ono).Delete()
		}
		for _, pid := range productIDs {
			_, _ = dao.VipProducts.Ctx(ctx).Where("id", pid).Delete()
		}
		for _, dev := range bannedDevices {
			_, _ = dao.BannedDevices.Ctx(ctx).Where("device_id", dev).Delete()
		}
		if len(userIDs) > 0 {
			_, _ = dao.ImMessages.Ctx(ctx).WhereIn("from_user_id", userIDs).Delete()
			_, _ = dao.ImMessages.Ctx(ctx).WhereIn("to_user_id", userIDs).Delete()
			_, _ = dao.ImConversations.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.ImConversations.Ctx(ctx).WhereIn("peer_user_id", userIDs).Delete()
			_, _ = dao.Blacklist.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.Blacklist.Ctx(ctx).WhereIn("target_user_id", userIDs).Delete()
			_, _ = dao.Reports.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.Reports.Ctx(ctx).WhereIn("target_user_id", userIDs).Delete()
			_, _ = dao.Follows.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.Follows.Ctx(ctx).WhereIn("target_user_id", userIDs).Delete()
			_, _ = dao.ProfileVisits.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.ProfileVisits.Ctx(ctx).WhereIn("visitor_user_id", userIDs).Delete()
			_, _ = dao.WechatUnlocks.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.VipUsageRecords.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.VipDailyUsage.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.UserMemberships.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.Invitations.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.MomentLikes.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.Moments.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.UserLocations.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.UserVideos.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.UserPhotos.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.UserVerifications.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.UserDevices.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.UserProfiles.Ctx(ctx).WhereIn("user_id", userIDs).Delete()
			_, _ = dao.Users.Ctx(ctx).WhereIn("id", userIDs).Delete()
		}
		for _, aid := range adminIDs {
			_, _ = dao.AdminAuditLogs.Ctx(ctx).Where("admin_id", aid).Delete()
			_, _ = dao.SysConfigs.Ctx(ctx).Where("updated_by", aid).Data(g.Map{"updated_by": nil}).Update()
			_, _ = dao.AdminUsers.Ctx(ctx).Where("id", aid).Delete()
		}
		for _, rid := range roleIDs {
			_, _ = dao.AdminRoles.Ctx(ctx).Where("id", rid).Delete()
		}
	})

	// Admin login
	adLogin := c.call("POST", "/admin/v1/public/login", "", g.Map{"username": "biz-admin-" + suffix, "password": "admin-pass-123"})
	require.Equal(t, 0, adLogin.Code, adLogin.Message)
	var adLoginRes struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(adLogin.Data, &adLoginRes))
	adminToken := adLoginRes.Token

	// Enable all authority switches + keyword filter for business tests
	setCfg := func(key string, val any) {
		rev, e := dao.SysConfigs.Ctx(ctx).Where("key", key).Value("revision")
		require.NoError(t, e)
		res := c.call("PUT", "/admin/v1/configs/"+key, adminToken, g.Map{"value": val, "revision": rev.Int64()})
		require.Equal(t, 0, res.Code, key+": "+res.Message)
	}
	for _, k := range []string{"app.vxAuthority", "app.chatAuthority", "app.videoAuthority", "app.dynamicAuthority", "app.filterAuthority", "app.visitorAuthority"} {
		setCfg(k, true)
	}
	setCfg("app.keywordFiltering", "违禁词")

	// Helper: register user via SMS -> Step1 -> Step2
	registerUser := func(phone, dev, sex, nick, city string) (int64, string, string) {
		redisKeys = append(redisKeys, "miliao:sms_rate:"+phone, "miliao:local_sms:"+phone)
		smsRes := c.call("POST", "/app/v1/public/auth/sms", "", g.Map{"phone": phone, "purpose": "register", "deviceId": dev})
		require.Equal(t, 0, smsRes.Code, smsRes.Message)
		codeVal, e := g.Redis().Do(ctx, "GET", "miliao:local_sms:"+phone)
		require.NoError(t, e)

		regRes := c.call("POST", "/app/v1/public/auth/register", "", g.Map{
			"phone": phone, "password": "pass12345", "deviceId": dev, "agreeTerms": true, "code": codeVal.String(),
		})
		require.Equal(t, 0, regRes.Code, regRes.Message)
		var rr struct {
			Token  string `json:"token"`
			UserID int64  `json:"userId"`
		}
		require.NoError(t, json.Unmarshal(regRes.Data, &rr))
		userIDs = append(userIDs, rr.UserID)
		redisKeys = append(redisKeys, "miliao:token_version:app:"+strconv.FormatInt(rr.UserID, 10), "miliao:online:"+strconv.FormatInt(rr.UserID, 10), "miliao:local_push:"+strconv.FormatInt(rr.UserID, 10))

		avatarKey := uploadSampleMedia(t, c, storage, rr.Token, "avatar", "image/png", encodePNG(t, nil), &objectKeys)
		step1 := c.call("PUT", "/app/v1/user/onboarding/basic", rr.Token, g.Map{
			"avatarKey": avatarKey, "nickname": nick, "birthday": "1998-05-20", "province": "上海", "city": city, "sex": sex,
		})
		require.Equal(t, 0, step1.Code, step1.Message)

		// Gender cannot be changed once set
		altSex := "female"
		if sex == "female" {
			altSex = "male"
		}
		require.Equal(t, consts.ErrForbidden.Code(), c.call("PUT", "/app/v1/user/onboarding/basic", rr.Token, g.Map{
			"avatarKey": avatarKey, "nickname": nick, "birthday": "1998-05-20", "province": "上海", "city": city, "sex": altSex,
		}).Code)

		step2 := c.call("PUT", "/app/v1/user/onboarding/charm", rr.Token, g.Map{
			"portraitTags": []string{"旅行控", "美食家"}, "signature": "你好世界",
		})
		require.Equal(t, 0, step2.Code, step2.Message)
		return rr.UserID, rr.Token, avatarKey
	}

	malePhone := "131" + tail8
	femalePhone := "132" + tail8
	male2Phone := "133" + tail8
	maleID, maleToken, _ := registerUser(malePhone, "dev-m1-"+suffix, "male", "男一号", "上海市")
	femaleID, femaleToken, femaleAvatar := registerUser(femalePhone, "dev-f1-"+suffix, "female", "女一号", "上海市")
	male2ID, _, _ := registerUser(male2Phone, "dev-m2-"+suffix, "male", "男二号", "杭州市")

	// 1. Female has 5 free chat trials; Male has 0; ResetFemaleDailyFreeQuota restores to 5
	vipStatusF := c.call("GET", "/app/v1/vip/status", femaleToken, nil)
	require.Contains(t, string(vipStatusF.Data), `"femaleChatRemaining":5`)
	startChatF := c.call("POST", "/app/v1/im/conversations", femaleToken, g.Map{"peerUserId": maleID})
	require.Equal(t, 0, startChatF.Code, startChatF.Message)
	require.Contains(t, string(startChatF.Data), `"remaining":4`)
	require.NoError(t, userlogic.ResetFemaleDailyFreeQuota(ctx))
	require.Contains(t, string(c.call("GET", "/app/v1/vip/status", femaleToken, nil).Data), `"femaleChatRemaining":5`)

	// Male starts chat before VIP -> denied (10701)
	require.Equal(t, consts.ErrVipRequired.Code(), c.call("POST", "/app/v1/im/conversations", maleToken, g.Map{"peerUserId": femaleID}).Code)

	// 2. Female WeChat bind rule + Real-person + Album + Avatar change anti-cheat + Video review
	require.Equal(t, consts.ErrRealPersonRequiredForWechat.Code(), c.call("PUT", "/app/v1/user/wechat", femaleToken, g.Map{"wechat": "wx_female_888"}).Code)

	badAvatar := uploadSampleMedia(t, c, storage, femaleToken, "avatar", "image/png", encodePNG(t, []byte("MILIAO_NO_FACE_FIXTURE")), &objectKeys)
	fqBad := c.call("POST", "/app/v1/verify/face-quality", femaleToken, g.Map{"avatarKey": badAvatar})
	require.Contains(t, string(fqBad.Data), `"passed":false`)
	fqGood := c.call("POST", "/app/v1/verify/face-quality", femaleToken, g.Map{"avatarKey": femaleAvatar})
	require.Contains(t, string(fqGood.Data), `"passed":true`)

	livSess := c.call("POST", "/app/v1/verify/liveness-session", femaleToken, nil)
	var ls struct {
		SessionID string `json:"sessionId"`
	}
	require.NoError(t, json.Unmarshal(livSess.Data, &ls))
	evKey := uploadSampleMedia(t, c, storage, femaleToken, "liveness", "image/png", encodePNG(t, nil), &objectKeys)
	rpRes := c.call("POST", "/app/v1/verify/real-person", femaleToken, g.Map{"sessionId": ls.SessionID, "evidenceKey": evKey})
	require.Equal(t, 0, rpRes.Code, rpRes.Message)
	require.Contains(t, string(rpRes.Data), `"verified":true`)

	// Female can now bind wechat!
	require.Equal(t, 0, c.call("PUT", "/app/v1/user/wechat", femaleToken, g.Map{"wechat": "wx_female_888"}).Code)

	// Upload 5 matching photos -> Album verified! Delete 1 -> unverified!
	photoKeys := make([]string, 0, 5)
	for i := 0; i < 5; i++ {
		photoKeys = append(photoKeys, uploadSampleMedia(t, c, storage, femaleToken, "photo", "image/png", encodePNG(t, nil), &objectKeys))
	}
	addP := c.call("POST", "/app/v1/user/photos", femaleToken, g.Map{"objectKeys": photoKeys})
	require.Equal(t, 0, addP.Code, addP.Message)
	var photosRes struct {
		Items []struct {
			ID          int64 `json:"id"`
			FaceMatched bool  `json:"faceMatched"`
		} `json:"items"`
	}
	require.NoError(t, json.Unmarshal(addP.Data, &photosRes))
	require.Len(t, photosRes.Items, 5)
	require.True(t, photosRes.Items[0].FaceMatched)
	require.Contains(t, string(c.call("GET", "/app/v1/verify/status", femaleToken, nil).Data), `"album":true`)

	// Other user cannot delete female's photo
	require.Equal(t, consts.ErrNotResourceOwner.Code(), c.call("DELETE", fmt.Sprintf("/app/v1/user/photos/%d", photosRes.Items[0].ID), maleToken, nil).Code)
	// Delete 1 -> album becomes false
	require.Equal(t, 0, c.call("DELETE", fmt.Sprintf("/app/v1/user/photos/%d", photosRes.Items[0].ID), femaleToken, nil).Code)
	require.Contains(t, string(c.call("GET", "/app/v1/verify/status", femaleToken, nil).Data), `"album":false`)

	// Re-add 1 matching photo -> album becomes true, then change avatar -> BOTH realPerson and album revoke!
	extraP := uploadSampleMedia(t, c, storage, femaleToken, "photo", "image/png", encodePNG(t, nil), &objectKeys)
	require.Equal(t, 0, c.call("POST", "/app/v1/user/photos", femaleToken, g.Map{"objectKeys": []string{extraP}}).Code)
	require.Contains(t, string(c.call("GET", "/app/v1/verify/status", femaleToken, nil).Data), `"album":true`)

	newAvatar := uploadSampleMedia(t, c, storage, femaleToken, "avatar", "image/png", encodePNG(t, nil), &objectKeys)
	updP := c.call("PUT", "/app/v1/user/me", femaleToken, g.Map{
		"avatarKey": newAvatar, "nickname": "女一号", "birthday": "1998-05-20", "province": "上海", "city": "上海市",
		"heightCm": 168, "occupation": "设计", "relationship": "single", "signature": "新签名", "portraitTags": []string{"摄影"},
	})
	require.Equal(t, 0, updP.Code, updP.Message)
	stAfterAvatar := c.call("GET", "/app/v1/verify/status", femaleToken, nil)
	require.Contains(t, string(stAfterAvatar.Data), `"realPerson":false`)
	require.Contains(t, string(stAfterAvatar.Data), `"album":false`)

	// Video upload + visibility + admin review
	vidBytes := generateTestVideoBytes(t)
	vidKey := uploadSampleMedia(t, c, storage, femaleToken, "video", "video/mp4", vidBytes, &objectKeys)
	addV := c.call("POST", "/app/v1/user/videos", femaleToken, g.Map{"objectKey": vidKey, "sizeBytes": len(vidBytes)})
	require.Equal(t, 0, addV.Code, addV.Message)
	var vidCreated struct {
		ID int64 `json:"id"`
	}
	require.NoError(t, json.Unmarshal(addV.Data, &vidCreated))
	require.Contains(t, string(c.call("GET", fmt.Sprintf("/app/v1/users/%d/videos", femaleID), femaleToken, nil).Data), `"pending"`)
	require.Contains(t, string(c.call("GET", fmt.Sprintf("/app/v1/users/%d/videos", femaleID), maleToken, nil).Data), `"total":0`)
	require.Equal(t, 0, c.call("PUT", fmt.Sprintf("/admin/v1/videos/%d/review", vidCreated.ID), adminToken, g.Map{"status": "approved", "reason": "ok"}).Code)
	require.Contains(t, string(c.call("GET", "/app/v1/verify/status", femaleToken, nil).Data), `"video":true`)
	require.Contains(t, string(c.call("GET", fmt.Sprintf("/app/v1/users/%d/videos", femaleID), maleToken, nil).Data), `"total":1`)

	// 3. Location footprints, POIs, Cities, Same-sex isolation
	require.Equal(t, 0, c.call("POST", "/app/v1/location", femaleToken, g.Map{"latitude": 31.2304, "longitude": 121.4737}).Code)
	require.Equal(t, 0, c.call("POST", "/app/v1/location", femaleToken, g.Map{"latitude": 30.2741, "longitude": 120.1551}).Code)
	require.Equal(t, 0, c.call("POST", "/app/v1/location", femaleToken, g.Map{"latitude": 31.2305, "longitude": 121.4738}).Code)
	require.Equal(t, 0, c.call("POST", "/app/v1/location", maleToken, g.Map{"latitude": 31.2300, "longitude": 121.4730}).Code)
	hist := c.call("GET", fmt.Sprintf("/app/v1/users/%d/locations", femaleID), maleToken, nil)
	require.Equal(t, 0, hist.Code, hist.Message)
	require.Contains(t, string(hist.Data), `"total":2`) // 上海市 & 杭州市 deduplicated

	require.Equal(t, consts.ErrSameSexDetailForbidden.Code(), c.call("GET", fmt.Sprintf("/app/v1/users/%d", male2ID), maleToken, nil).Code)
	require.Equal(t, consts.ErrFilterVipRequired.Code(), c.call("GET", "/app/v1/discovery/users?tab=recommended&city=杭州市&page=1&pageSize=10", maleToken, nil).Code)

	// 4. VIP Permanent Bug#1 + Huawei IAP + Alipay RSA2 + Quota Stacking + SVIP Privacy
	prodVIPRes := c.call("POST", "/admin/v1/vip/products", adminToken, g.Map{
		"tier": "vip", "name": "VIP永久", "priceFen": 9900, "months": 0, "isPermanent": true, "huaweiProductId": "vip_forever_" + suffix, "enabled": true,
	})
	require.Equal(t, 0, prodVIPRes.Code, prodVIPRes.Message)
	var prodVIP struct{ ID int64 `json:"id"` }
	require.NoError(t, json.Unmarshal(prodVIPRes.Data, &prodVIP))
	productIDs = append(productIDs, prodVIP.ID)
	_, err = dao.VipProducts.Ctx(ctx).Where("id", prodVIP.ID).Data(g.Map{"pay_quantity": 999}).Update()
	require.NoError(t, err)

	prodSVIPRes := c.call("POST", "/admin/v1/vip/products", adminToken, g.Map{
		"tier": "svip", "name": "SVIP月卡", "priceFen": 19900, "months": 1, "isPermanent": false, "huaweiProductId": "svip_m1_" + suffix, "enabled": true,
	})
	require.Equal(t, 0, prodSVIPRes.Code, prodSVIPRes.Message)
	var prodSVIP struct{ ID int64 `json:"id"` }
	require.NoError(t, json.Unmarshal(prodSVIPRes.Data, &prodSVIP))
	productIDs = append(productIDs, prodSVIP.ID)

	// Huawei IAP purchase for maleID (permanent VIP, pay_quantity becomes 1000 while is_permanent remains true)
	ord1Res := c.call("POST", "/app/v1/pay/orders", maleToken, g.Map{"productId": prodVIP.ID, "channel": "huawei_iap"})
	require.Equal(t, 0, ord1Res.Code, ord1Res.Message)
	var ord1 struct {
		Order struct {
			OrderNo string `json:"orderNo"`
		} `json:"order"`
	}
	require.NoError(t, json.Unmarshal(ord1Res.Data, &ord1))
	orderNos = append(orderNos, ord1.Order.OrderNo)

	hwPayload, _ := json.Marshal(map[string]any{
		"applicationId": "10086001", "orderId": "hw-tx-" + suffix, "productId": "vip_forever_" + suffix, "purchaseToken": "hw-tok-" + suffix, "purchaseState": 0,
	})
	hwSig, err := providers.SignRSA2(string(hwPayload), rsaKey)
	require.NoError(t, err)
	hwVer := c.call("POST", "/app/v1/pay/huawei/verify", maleToken, g.Map{
		"orderNo": ord1.Order.OrderNo, "purchaseToken": "hw-tok-" + suffix, "purchaseData": string(hwPayload), "signature": hwSig,
	})
	require.Equal(t, 0, hwVer.Code, hwVer.Message)

	// Replay same purchaseToken on a new order must fail with 10802
	ordReplayRes := c.call("POST", "/app/v1/pay/orders", maleToken, g.Map{"productId": prodVIP.ID, "channel": "huawei_iap"})
	var ordReplay struct{ Order struct{ OrderNo string `json:"orderNo"` } `json:"order"` }
	require.NoError(t, json.Unmarshal(ordReplayRes.Data, &ordReplay))
	orderNos = append(orderNos, ordReplay.Order.OrderNo)
	require.Equal(t, consts.ErrOrderAlreadyProcessed.Code(), c.call("POST", "/app/v1/pay/huawei/verify", maleToken, g.Map{
		"orderNo": ordReplay.Order.OrderNo, "purchaseToken": "hw-tok-" + suffix, "purchaseData": string(hwPayload), "signature": hwSig,
	}).Code)

	// Switch to Alipay channel -> huawei blocked, alipay allowed + callback RSA2 success/fail
	setCfg("app.harmonyAliPay", true)
	require.Equal(t, consts.ErrChannelDisabled.Code(), c.call("POST", "/app/v1/pay/orders", maleToken, g.Map{"productId": prodSVIP.ID, "channel": "huawei_iap"}).Code)
	ord2Res := c.call("POST", "/app/v1/pay/orders", maleToken, g.Map{"productId": prodSVIP.ID, "channel": "alipay"})
	require.Equal(t, 0, ord2Res.Code, ord2Res.Message)
	var ord2 struct {
		Order             struct{ OrderNo string `json:"orderNo"` } `json:"order"`
		AlipayOrderString string `json:"alipayOrderString"`
	}
	require.NoError(t, json.Unmarshal(ord2Res.Data, &ord2))
	orderNos = append(orderNos, ord2.Order.OrderNo)
	require.Contains(t, ord2.AlipayOrderString, "sign_type=RSA2")

	// Tampered Alipay callback -> fail
	formMap := map[string]string{
		"app_id":       "2026000100020003",
		"out_trade_no": ord2.Order.OrderNo,
		"trade_no":     "ali-tx-" + suffix,
		"trade_status": "TRADE_SUCCESS",
		"total_amount": "199.00",
		"sign_type":    "RSA2",
	}
	keys := make([]string, 0, len(formMap))
	for k := range formMap {
		if k != "sign_type" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var plainParts []string
	for _, k := range keys {
		plainParts = append(plainParts, k+"="+formMap[k])
	}
	aliSig, err := providers.SignRSA2(strings.Join(plainParts, "&"), rsaKey)
	require.NoError(t, err)

	postAlipay := func(vals url.Values) string {
		req, e := http.NewRequestWithContext(ctx, http.MethodPost, base+"/callback/v1/alipay", strings.NewReader(vals.Encode()))
		require.NoError(t, e)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, e := c.http.Do(req)
		require.NoError(t, e)
		defer func() { _ = resp.Body.Close() }()
		b, e := io.ReadAll(resp.Body)
		require.NoError(t, e)
		return string(b)
	}
	badVals := url.Values{}
	for k, v := range formMap {
		badVals.Set(k, v)
	}
	badVals.Set("sign", "tampered-signature")
	require.Equal(t, "fail", postAlipay(badVals))

	goodVals := url.Values{}
	for k, v := range formMap {
		goodVals.Set(k, v)
	}
	goodVals.Set("sign", aliSig)
	require.Equal(t, "success", postAlipay(goodVals))

	// Male now holds BOTH permanent VIP + SVIP -> stacked daily quota = 40!
	maleVIPStatus := c.call("GET", "/app/v1/vip/status", maleToken, nil)
	require.Contains(t, string(maleVIPStatus.Data), `"wechatRemaining":40`)
	require.Contains(t, string(maleVIPStatus.Data), `"isPermanent":true`)

	// Test repeated Wechat unlock doesn't double-deduct + Moment + Invitation + Visitors
	u1 := c.call("POST", fmt.Sprintf("/app/v1/users/%d/wechat/unlock", femaleID), maleToken, nil)
	require.Equal(t, 0, u1.Code, u1.Message)
	require.Contains(t, string(u1.Data), `"consumed":true`)
	require.Contains(t, string(u1.Data), `"remaining":39`)
	u2 := c.call("POST", fmt.Sprintf("/app/v1/users/%d/wechat/unlock", femaleID), maleToken, nil)
	require.Contains(t, string(u2.Data), `"consumed":false`)
	require.Contains(t, string(u2.Data), `"remaining":39`)

	// Male enables SVIP privacy (hideDistance + invisibleVisit) -> Female detail check
	require.Equal(t, 0, c.call("PUT", "/app/v1/user/privacy", maleToken, g.Map{"hideDistance": true, "hideLocations": true, "invisibleVisit": true}).Code)
	require.Equal(t, 0, c.call("GET", fmt.Sprintf("/app/v1/users/%d", femaleID), maleToken, nil).Code)
	// Invisible visit: female's visitors count remains 0
	visF := c.call("GET", "/app/v1/user/visitors?page=1&pageSize=10", femaleToken, nil)
	require.Contains(t, string(visF.Data), `"total":0`)
	// Female views male's detail -> female doesn't hide, so male gets visitor record AND male's distanceKm is null for female
	detM := c.call("GET", fmt.Sprintf("/app/v1/users/%d", maleID), femaleToken, nil)
	require.Contains(t, string(detM.Data), `"distanceKm":null`)
	require.Contains(t, string(c.call("GET", "/app/v1/user/visitors?page=1&pageSize=10", maleToken, nil).Data), `"total":1`)

	// Moment create (sensitive word filtered), like, delete ownership, news
	mCreated := c.call("POST", "/app/v1/moments", maleToken, g.Map{"kind": "text", "content": "含违禁词动态", "mediaKeys": []string{}})
	require.Equal(t, 0, mCreated.Code, mCreated.Message)
	var momID struct{ ID int64 `json:"id"` }
	require.NoError(t, json.Unmarshal(mCreated.Data, &momID))
	require.Contains(t, string(c.call("GET", fmt.Sprintf("/app/v1/moments/%d", momID.ID), femaleToken, nil).Data), `"含***动态"`)
	require.Equal(t, 0, c.call("POST", fmt.Sprintf("/app/v1/moments/%d/like", momID.ID), femaleToken, nil).Code)
	require.Contains(t, string(c.call("GET", "/app/v1/user/like-notifications?page=1&pageSize=10", maleToken, nil).Data), `"total":1`)

	newsCreate := c.call("POST", "/admin/v1/tourism/news", adminToken, g.Map{"title": "杭州西湖攻略", "content": "<p>欢迎</p>", "published": true})
	var nCreated struct{ ID int64 `json:"id"` }
	require.NoError(t, json.Unmarshal(newsCreate.Data, &nCreated))
	newsIDs = append(newsIDs, nCreated.ID)
	require.Contains(t, string(c.call("GET", "/app/v1/tourism/news?page=1&pageSize=10", maleToken, nil).Data), "杭州西湖攻略")

	invCreate := c.call("POST", "/app/v1/invitations", maleToken, g.Map{
		"scene": "travel", "originCity": "上海市", "destinationCity": "杭州市", "startsOn": "2026-12-01", "endsOn": "2026-12-03", "plan": "周末游", "poiName": "西湖", "latitude": 30.25, "longitude": 120.14,
	})
	var invID struct{ ID int64 `json:"id"` }
	require.NoError(t, json.Unmarshal(invCreate.Data, &invID))
	require.Equal(t, consts.ErrNotResourceOwner.Code(), c.call("DELETE", fmt.Sprintf("/app/v1/invitations/%d", invID.ID), femaleToken, nil).Code)

	// 5. Real WebSocket IM + real-time blacklist rejection + unblock + offline Push
	connM, respM, err := websocket.DefaultDialer.Dial(wsBase+"/app/v1/im/ws?token="+url.QueryEscape(maleToken), nil)
	require.NoError(t, err)
	if respM != nil {
		_ = respM.Body.Close()
	}
	defer func() { _ = connM.Close() }()

	connF, respF, err := websocket.DefaultDialer.Dial(wsBase+"/app/v1/im/ws?token="+url.QueryEscape(femaleToken), nil)
	require.NoError(t, err)
	if respF != nil {
		_ = respF.Body.Close()
	}

	// Ping / Pong
	require.NoError(t, connM.WriteJSON(map[string]any{"type": "ping", "seq": "p1", "ts": time.Now().UnixMilli(), "data": map[string]any{}}))
	var pongFrame v1im.WSFrame
	require.NoError(t, connM.ReadJSON(&pongFrame))
	require.Equal(t, v1im.WSFramePong, pongFrame.Type)

	// Male sends text with sensitive word -> Male receives msg_ack, Female receives msg_deliver
	require.NoError(t, connM.WriteJSON(map[string]any{
		"type": "msg_send", "seq": "s1", "ts": time.Now().UnixMilli(),
		"data": v1im.WSMsgSendData{ClientMsgID: "cmsg-1-" + suffix, ToUserID: femaleID, MsgType: "text", Content: "你好违禁词"},
	}))
	var ack1, deliv1 v1im.WSFrame
	require.NoError(t, connM.ReadJSON(&ack1))
	require.Equal(t, v1im.WSFrameMsgAck, ack1.Type)
	require.Contains(t, string(ack1.Data), `"accepted":true`)

	require.NoError(t, connF.ReadJSON(&deliv1))
	require.Equal(t, v1im.WSFrameMsgDeliver, deliv1.Type)
	require.Contains(t, string(deliv1.Data), "你好***")

	// Female blocks Male -> Male's NEXT WS message is blocked in real time (10901)!
	require.Equal(t, 0, c.call("POST", "/app/v1/blacklist", femaleToken, g.Map{"userId": maleID}).Code)
	require.NoError(t, connM.WriteJSON(map[string]any{
		"type": "msg_send", "seq": "s2", "ts": time.Now().UnixMilli(),
		"data": v1im.WSMsgSendData{ClientMsgID: "cmsg-2-" + suffix, ToUserID: femaleID, MsgType: "text", Content: "拉黑后发送"},
	}))
	var blockedFrame, ack2 v1im.WSFrame
	require.NoError(t, connM.ReadJSON(&blockedFrame))
	require.Equal(t, v1im.WSFrameBlacklistBlocked, blockedFrame.Type)
	require.NoError(t, connM.ReadJSON(&ack2))
	require.Equal(t, v1im.WSFrameMsgAck, ack2.Type)
	require.Contains(t, string(ack2.Data), `"accepted":false`)

	// Female unblocks Male + goes offline + binds pushToken -> Male sends -> triggers local Push!
	require.Equal(t, 0, c.call("DELETE", fmt.Sprintf("/app/v1/blacklist/%d", maleID), femaleToken, nil).Code)
	require.Equal(t, 0, c.call("PUT", "/app/v1/auth/device", femaleToken, g.Map{"deviceId": "dev-f1-" + suffix, "pushToken": "hw-push-tok-" + suffix}).Code)
	redisKeys = append(redisKeys, fmt.Sprintf("miliao:local_push:%d", femaleID))
	_ = connF.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
	_ = connF.Close()
	require.Eventually(t, func() bool {
		return !imlogic.DefaultHub.IsOnline(femaleID)
	}, 2*time.Second, 10*time.Millisecond)

	require.NoError(t, connM.WriteJSON(map[string]any{
		"type": "msg_send", "seq": "s3", "ts": time.Now().UnixMilli(),
		"data": v1im.WSMsgSendData{ClientMsgID: "cmsg-3-" + suffix, ToUserID: femaleID, MsgType: "text", Content: "离线推送消息"},
	}))
	var ack3 v1im.WSFrame
	require.NoError(t, connM.ReadJSON(&ack3))
	require.Contains(t, string(ack3.Data), `"accepted":true`)
	require.Eventually(t, func() bool {
		pushed, e := g.Redis().Do(ctx, "LRANGE", fmt.Sprintf("miliao:local_push:%d", femaleID), 0, 5)
		return e == nil && strings.Contains(pushed.String(), "离线推送消息")
	}, 3*time.Second, 20*time.Millisecond)

	// 6. Report, Admin Usage Refund idempotency, GrantQuota, Dashboard, DisableUser
	repRes := c.call("POST", "/app/v1/reports", maleToken, g.Map{
		"targetUserId": femaleID, "resourceType": "wechat", "content": "加不上微信", "evidenceKeys": []string{},
	})
	require.Equal(t, 0, repRes.Code, repRes.Message)

	usageRes := c.call("GET", fmt.Sprintf("/admin/v1/vip/usage?userId=%d&action=wechat&page=1&pageSize=10", maleID), adminToken, nil)
	var uList struct {
		Items []struct{ ID int64 `json:"id"` } `json:"items"`
	}
	require.NoError(t, json.Unmarshal(usageRes.Data, &uList))
	require.NotEmpty(t, uList.Items)
	// Double refund must be idempotent (+1 once)
	require.Equal(t, 0, c.call("POST", fmt.Sprintf("/admin/v1/vip/usage/%d/refund", uList.Items[0].ID), adminToken, g.Map{"reason": "售后核实"}).Code)
	require.Equal(t, 0, c.call("POST", fmt.Sprintf("/admin/v1/vip/usage/%d/refund", uList.Items[0].ID), adminToken, g.Map{"reason": "重复点击"}).Code)
	require.Contains(t, string(c.call("GET", "/app/v1/vip/status", maleToken, nil).Data), `"wechatRemaining":40`)

	// Dashboard & Order export
	dash := c.call("GET", "/admin/v1/dashboard", adminToken, nil)
	require.Equal(t, 0, dash.Code, dash.Message)
	exp := c.call("GET", "/admin/v1/orders/export?page=1&pageSize=20", adminToken, nil)
	require.Equal(t, 0, exp.Code, exp.Message)
	require.Contains(t, string(exp.Data), `"downloadUrl":"http`)

	// Disable male2 bans its device and blocks login
	bannedDevices = append(bannedDevices, "dev-m2-"+suffix)
	require.Equal(t, 0, c.call("POST", fmt.Sprintf("/admin/v1/users/%d/disable", male2ID), adminToken, g.Map{"reason": "风控测试"}).Code)
	require.Equal(t, consts.ErrDeviceBanned.Code(), c.call("POST", "/app/v1/public/auth/login", "", g.Map{
		"phone": male2Phone, "password": "pass12345", "deviceId": "dev-m2-" + suffix, "agreeTerms": true,
	}).Code)
	require.Equal(t, 0, c.call("DELETE", fmt.Sprintf("/admin/v1/banned-devices/%s", "dev-m2-"+suffix), adminToken, nil).Code)
}
