package providers

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRSA2AlipayAndHuaweiHelpers(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(priv),
	})
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	require.NoError(t, err)
	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubDER,
	})

	t.Setenv("ALIPAY_APP_ID", "2026000100020003")
	t.Setenv("ALIPAY_PRIVATE_KEY", string(privPEM))
	t.Setenv("ALIPAY_PUBLIC_KEY", string(pubPEM))
	t.Setenv("ALIPAY_NOTIFY_URL", "https://api.example.com/callback/v1/alipay")

	orderStr, err := BuildAlipayOrderString("ML202611240001", "VIP月卡", 9800)
	require.NoError(t, err)
	parsed, err := url.ParseQuery(orderStr)
	require.NoError(t, err)
	require.Equal(t, "RSA2", parsed.Get("sign_type"))
	require.NotEmpty(t, parsed.Get("sign"))

	notifyParams := map[string]string{
		"app_id":       "2026000100020003",
		"out_trade_no": "ML202611240001",
		"trade_no":     "202611242200140001",
		"trade_status": "TRADE_SUCCESS",
		"total_amount": "98.00",
		"sign_type":    "RSA2",
	}
	sig, err := SignRSA2("app_id=2026000100020003&out_trade_no=ML202611240001&total_amount=98.00&trade_no=202611242200140001&trade_status=TRADE_SUCCESS", priv)
	require.NoError(t, err)
	notifyParams["sign"] = sig
	require.NoError(t, VerifyAlipayNotify(notifyParams))

	notifyParams["total_amount"] = "0.01"
	require.Error(t, VerifyAlipayNotify(notifyParams))

	// Huawei IAP signature check
	t.Setenv("HUAWEI_APP_ID", "10086001")
	t.Setenv("HUAWEI_IAP_PUBLIC_KEY", string(pubPEM))
	purchaseDataBytes, _ := json.Marshal(map[string]any{
		"applicationId": "10086001",
		"orderId":       "hw-order-991",
		"productId":     "vip_forever",
		"purchaseToken": "tok-abc-123",
		"purchaseState": 0,
	})
	hwSig, err := SignRSA2(string(purchaseDataBytes), priv)
	require.NoError(t, err)
	receipt, err := VerifyHuaweiIAP("tok-abc-123", string(purchaseDataBytes), hwSig)
	require.NoError(t, err)
	require.Equal(t, "huawei:hw-order-991", receipt.TransactionNo)
	require.Equal(t, "vip_forever", receipt.ProductID)

	_, err = VerifyHuaweiIAP("wrong-tok", string(purchaseDataBytes), hwSig)
	require.Error(t, err)
}

func TestGeoAndDistanceHelpers(t *testing.T) {
	// Approximate distance Shanghai (31.23, 121.47) -> Hangzhou (30.27, 120.15) ~ 165km
	d := HaversineKM(31.2304, 121.4737, 30.2741, 120.1551)
	require.Greater(t, d, 150.0)
	require.Less(t, d, 180.0)

	reg, err := (LocalIPGeo{}).Lookup(context.Background(), "127.0.0.1")
	require.NoError(t, err)
	require.Equal(t, "内网调试", reg)
	require.NotEmpty(t, ChinaCities())
}
