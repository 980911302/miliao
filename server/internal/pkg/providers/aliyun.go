package providers

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type AliyunSMS struct{}

func (AliyunSMS) Send(ctx context.Context, r SMSRequest) error {
	id, secret := os.Getenv("ALIYUN_ACCESS_KEY_ID"), os.Getenv("ALIYUN_ACCESS_KEY_SECRET")
	if id == "" || secret == "" || r.SignName == "" || r.TemplateCode == "" {
		return unavailable()
	}
	param, _ := json.Marshal(map[string]string{"code": r.Code})
	q := url.Values{"AccessKeyId": {id}, "Action": {"SendSms"}, "Format": {"JSON"}, "Version": {"2017-05-25"}, "RegionId": {"cn-hangzhou"}, "SignatureMethod": {"HMAC-SHA1"}, "SignatureVersion": {"1.0"}, "SignatureNonce": {uuid.NewString()}, "Timestamp": {time.Now().UTC().Format("2006-01-02T15:04:05Z")}, "PhoneNumbers": {r.Phone}, "SignName": {r.SignName}, "TemplateCode": {r.TemplateCode}, "TemplateParam": {string(param)}}
	escape := func(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
	canonical := strings.ReplaceAll(q.Encode(), "+", "%20")
	mac := hmac.New(sha1.New, []byte(secret+"&"))
	_, _ = mac.Write([]byte("POST&%2F&" + escape(canonical)))
	q.Set("Signature", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, "https://dysmsapi.aliyuncs.com/", strings.NewReader(q.Encode()))
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, e := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if e != nil {
		return e
	}
	defer func() { _ = resp.Body.Close() }()
	var out struct{ Code string }
	if resp.StatusCode != 200 {
		return unavailable()
	}
	if e = json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&out); e != nil {
		return e
	}
	if out.Code != "OK" {
		return unavailable()
	}
	return nil
}
