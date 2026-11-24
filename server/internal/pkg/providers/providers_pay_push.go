package providers

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type PushSender interface {
	SendOfflineMessage(ctx context.Context, userID int64, pushTokens []string, title, body string, extras map[string]string) error
}

type LocalPushSender struct{}

func (LocalPushSender) SendOfflineMessage(ctx context.Context, userID int64, pushTokens []string, title, body string, extras map[string]string) error {
	if os.Getenv("PUSH_PROVIDER") != "local" {
		return unavailable()
	}
	payload, e := json.Marshal(map[string]any{
		"userId":     userID,
		"pushTokens": pushTokens,
		"title":      title,
		"body":       body,
		"extras":     extras,
		"sentAt":     time.Now().Unix(),
	})
	if e != nil {
		return e
	}
	_, e = g.Redis().Do(ctx, "LPUSH", fmt.Sprintf("miliao:local_push:%d", userID), string(payload))
	if e == nil {
		_, _ = g.Redis().Do(ctx, "LTRIM", fmt.Sprintf("miliao:local_push:%d", userID), 0, 49)
	}
	return e
}

type HuaweiPushSender struct{}

func (HuaweiPushSender) SendOfflineMessage(ctx context.Context, _ int64, pushTokens []string, title, body string, extras map[string]string) error {
	clientID := os.Getenv("HUAWEI_PUSH_CLIENT_ID")
	clientSecret := os.Getenv("HUAWEI_PUSH_CLIENT_SECRET")
	appID := os.Getenv("HUAWEI_APP_ID")
	if clientID == "" || clientSecret == "" || appID == "" || len(pushTokens) == 0 {
		return unavailable()
	}
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {clientID},
		"client_secret": {clientSecret},
	}
	tokenReq, e := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth-login.cloud.huawei.com/oauth2/v3/token", strings.NewReader(form.Encode()))
	if e != nil {
		return e
	}
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpClient := &http.Client{Timeout: 10 * time.Second}
	tokenResp, e := httpClient.Do(tokenReq)
	if e != nil {
		return e
	}
	defer func() { _ = tokenResp.Body.Close() }()
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if tokenResp.StatusCode != http.StatusOK {
		return unavailable()
	}
	if e = json.NewDecoder(io.LimitReader(tokenResp.Body, 16384)).Decode(&tok); e != nil || tok.AccessToken == "" {
		return unavailable()
	}

	extraBytes, _ := json.Marshal(extras)
	msgBody, _ := json.Marshal(map[string]any{
		"validate_only": false,
		"message": map[string]any{
			"token": pushTokens,
			"data":  string(extraBytes),
			"notification": map[string]any{
				"title": title,
				"body":  body,
			},
			"android": map[string]any{
				"notification": map[string]any{
					"title":        title,
					"body":         body,
					"click_action": map[string]any{"type": 3},
				},
			},
		},
	})
	pushURL := fmt.Sprintf("https://push-api.cloud.huawei.com/v1/%s/messages:send", url.PathEscape(appID))
	pushReq, e := http.NewRequestWithContext(ctx, http.MethodPost, pushURL, bytes.NewReader(msgBody))
	if e != nil {
		return e
	}
	pushReq.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	pushReq.Header.Set("Content-Type", "application/json")
	pushResp, e := httpClient.Do(pushReq)
	if e != nil {
		return e
	}
	defer func() { _ = pushResp.Body.Close() }()
	if pushResp.StatusCode != http.StatusOK {
		return unavailable()
	}
	return nil
}

func NewPushSender() (PushSender, error) {
	switch os.Getenv("PUSH_PROVIDER") {
	case "local":
		return LocalPushSender{}, nil
	case "huawei":
		return HuaweiPushSender{}, nil
	default:
		return nil, unavailable()
	}
}

// ParseRSAPrivateKey supports PKCS#1 or PKCS#8 PEM keys as well as raw base64 PKCS#8.
func ParseRSAPrivateKey(raw string) (*rsa.PrivateKey, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("empty private key")
	}
	var der []byte
	if strings.Contains(raw, "BEGIN ") {
		block, _ := pem.Decode([]byte(raw))
		if block == nil {
			return nil, errors.New("invalid pem private key")
		}
		der = block.Bytes
	} else {
		var err error
		der, err = base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, err
		}
	}
	if k, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return k, nil
	}
	kAny, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	k, ok := kAny.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not rsa private key")
	}
	return k, nil
}

// ParseRSAPublicKey supports PKIX PEM keys or raw base64 PKIX public keys.
func ParseRSAPublicKey(raw string) (*rsa.PublicKey, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("empty public key")
	}
	var der []byte
	if strings.Contains(raw, "BEGIN ") {
		block, _ := pem.Decode([]byte(raw))
		if block == nil {
			return nil, errors.New("invalid pem public key")
		}
		der = block.Bytes
	} else {
		var err error
		der, err = base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, err
		}
	}
	kAny, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	k, ok := kAny.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not rsa public key")
	}
	return k, nil
}

func SignRSA2(content string, key *rsa.PrivateKey) (string, error) {
	sum := sha256.Sum256([]byte(content))
	sig, err := rsa.SignPKCS1v15(nil, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func VerifyRSA2(content, sigB64 string, pub *rsa.PublicKey) error {
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sigB64))
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(content))
	return rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], sig)
}

type HuaweiVerifiedReceipt struct {
	TransactionNo     string
	ProductID         string
	PurchaseState     int
	PurchaseTokenHash string
}

// VerifyHuaweiIAP checks Huawei InAppPurchaseData RSA2 signature and validates purchase state.
func VerifyHuaweiIAP(purchaseToken, purchaseData, signature string) (HuaweiVerifiedReceipt, error) {
	pubRaw := os.Getenv("HUAWEI_IAP_PUBLIC_KEY")
	pub, err := ParseRSAPublicKey(pubRaw)
	if err != nil {
		return HuaweiVerifiedReceipt{}, unavailable()
	}
	if err = VerifyRSA2(purchaseData, signature, pub); err != nil {
		return HuaweiVerifiedReceipt{}, err
	}
	var data struct {
		ApplicationID string `json:"applicationId"`
		OrderID       string `json:"orderId"`
		ProductID     string `json:"productId"`
		PurchaseToken string `json:"purchaseToken"`
		PurchaseState int    `json:"purchaseState"`
	}
	if err = json.Unmarshal([]byte(purchaseData), &data); err != nil {
		return HuaweiVerifiedReceipt{}, err
	}
	if expectedApp := os.Getenv("HUAWEI_APP_ID"); expectedApp != "" && data.ApplicationID != "" && data.ApplicationID != expectedApp {
		return HuaweiVerifiedReceipt{}, errors.New("huawei app id mismatch")
	}
	if data.PurchaseToken != "" && data.PurchaseToken != purchaseToken {
		return HuaweiVerifiedReceipt{}, errors.New("purchase token mismatch")
	}
	if data.OrderID == "" || data.ProductID == "" || data.PurchaseState != 0 {
		return HuaweiVerifiedReceipt{}, errors.New("invalid purchase state")
	}
	hash := sha256.Sum256([]byte(purchaseToken))
	return HuaweiVerifiedReceipt{
		TransactionNo:     "huawei:" + data.OrderID,
		ProductID:         data.ProductID,
		PurchaseState:     data.PurchaseState,
		PurchaseTokenHash: hex.EncodeToString(hash[:]),
	}, nil
}

// BuildAlipayOrderString constructs an RSA2-signed Alipay App Pay order string.
func BuildAlipayOrderString(orderNo, subject string, priceFen int64) (string, error) {
	appID := os.Getenv("ALIPAY_APP_ID")
	priv, err := ParseRSAPrivateKey(os.Getenv("ALIPAY_PRIVATE_KEY"))
	if appID == "" || err != nil {
		return "", unavailable()
	}
	biz, err := json.Marshal(map[string]any{
		"out_trade_no": orderNo,
		"total_amount": fmt.Sprintf("%.2f", float64(priceFen)/100.0),
		"subject":      subject,
		"product_code": "QUICK_MSECURITY_PAY",
	})
	if err != nil {
		return "", err
	}
	params := map[string]string{
		"app_id":      appID,
		"method":      "alipay.trade.app.pay",
		"format":      "JSON",
		"charset":     "utf-8",
		"sign_type":   "RSA2",
		"timestamp":   time.Now().In(time.FixedZone("CST", 8*3600)).Format("2006-01-02 15:04:05"),
		"version":     "1.0",
		"notify_url":  os.Getenv("ALIPAY_NOTIFY_URL"),
		"biz_content": string(biz),
	}
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if v != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	plainParts := make([]string, 0, len(keys))
	encodedParts := make([]string, 0, len(keys))
	for _, k := range keys {
		plainParts = append(plainParts, k+"="+params[k])
		encodedParts = append(encodedParts, k+"="+url.QueryEscape(params[k]))
	}
	sig, err := SignRSA2(strings.Join(plainParts, "&"), priv)
	if err != nil {
		return "", err
	}
	encodedParts = append(encodedParts, "sign="+url.QueryEscape(sig))
	return strings.Join(encodedParts, "&"), nil
}

// VerifyAlipayNotify verifies Alipay RSA2 async notification signature strictly.
func VerifyAlipayNotify(params map[string]string) error {
	pub, err := ParseRSAPublicKey(os.Getenv("ALIPAY_PUBLIC_KEY"))
	if err != nil {
		return unavailable()
	}
	if expectedApp := os.Getenv("ALIPAY_APP_ID"); expectedApp != "" && params["app_id"] != expectedApp {
		return errors.New("alipay app_id mismatch")
	}
	if params["sign_type"] != "RSA2" || strings.TrimSpace(params["sign"]) == "" {
		return errors.New("missing RSA2 signature")
	}
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || k == "sign_type" || v == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+params[k])
	}
	return VerifyRSA2(strings.Join(parts, "&"), params["sign"], pub)
}

func FormatFenYuan(fen int64) string {
	return strconv.FormatFloat(float64(fen)/100.0, 'f', 2, 64)
}
