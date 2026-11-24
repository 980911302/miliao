package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

type FaceVerifier interface {
	CheckFaceQuality(ctx context.Context, imageBytes []byte) (passed bool, reason string, err error)
	CreateLivenessSession(ctx context.Context, userID int64) (sdkToken string, err error)
	VerifyLivenessAndCompare(ctx context.Context, sessionID string, avatarBytes, evidenceBytes []byte) (score float64, providerRef string, err error)
	CompareFaces(ctx context.Context, avatarBytes, photoBytes []byte) (score float64, err error)
}

type SandboxFaceVerifier struct{}

func (SandboxFaceVerifier) CheckFaceQuality(_ context.Context, b []byte) (bool, string, error) {
	if os.Getenv("FACE_PROVIDER") != "sandbox" {
		return false, "", unavailable()
	}
	ct := http.DetectContentType(b)
	if ct != "image/png" && ct != "image/jpeg" {
		return false, "头像图片格式不支持", nil
	}
	if bytes.Contains(b, []byte("MILIAO_NO_FACE_FIXTURE")) {
		return false, "未检测到清晰正面人脸", nil
	}
	return true, "ok", nil
}

func (SandboxFaceVerifier) CreateLivenessSession(_ context.Context, userID int64) (string, error) {
	if os.Getenv("FACE_PROVIDER") != "sandbox" {
		return "", unavailable()
	}
	return fmt.Sprintf("sbx-%d-%s", userID, uuid.NewString()), nil
}

func (SandboxFaceVerifier) VerifyLivenessAndCompare(_ context.Context, sessionID string, avatarBytes, evidenceBytes []byte) (float64, string, error) {
	if os.Getenv("FACE_PROVIDER") != "sandbox" {
		return 0, "", unavailable()
	}
	ct := http.DetectContentType(evidenceBytes)
	if ct != "image/png" && ct != "image/jpeg" {
		return 0, "", nil
	}
	if bytes.Contains(evidenceBytes, []byte("MILIAO_LOW_SCORE_FIXTURE")) || bytes.Contains(avatarBytes, []byte("MILIAO_LOW_SCORE_FIXTURE")) {
		return 45.0, "sandbox:" + sessionID, nil
	}
	return 95.0, "sandbox:" + sessionID, nil
}

func (SandboxFaceVerifier) CompareFaces(_ context.Context, avatarBytes, photoBytes []byte) (float64, error) {
	if os.Getenv("FACE_PROVIDER") != "sandbox" {
		return 0, unavailable()
	}
	ct := http.DetectContentType(photoBytes)
	if ct != "image/png" && ct != "image/jpeg" {
		return 0, nil
	}
	if bytes.Contains(photoBytes, []byte("MILIAO_LOW_SCORE_FIXTURE")) || bytes.Contains(avatarBytes, []byte("MILIAO_LOW_SCORE_FIXTURE")) {
		return 45.0, nil
	}
	return 92.0, nil
}

type HTTPFaceVerifier struct{}

func (HTTPFaceVerifier) postJSON(ctx context.Context, path string, payload any, out any) error {
	base, key := strings.TrimRight(os.Getenv("FACE_ENDPOINT"), "/"), os.Getenv("FACE_API_KEY")
	u, e := url.Parse(base)
	if e != nil || u.Scheme != "https" || key == "" {
		return unavailable()
	}
	body, e := json.Marshal(payload)
	if e != nil {
		return e
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, base+path, bytes.NewReader(body))
	if e != nil {
		return e
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	resp, e := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if e != nil {
		return e
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return unavailable()
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 16384)).Decode(out)
}

func (h HTTPFaceVerifier) CheckFaceQuality(ctx context.Context, imageBytes []byte) (bool, string, error) {
	var res struct {
		Passed bool   `json:"passed"`
		Reason string `json:"reason"`
	}
	e := h.postJSON(ctx, "/face-quality", map[string]any{"image": imageBytes}, &res)
	return res.Passed, res.Reason, e
}

func (h HTTPFaceVerifier) CreateLivenessSession(ctx context.Context, userID int64) (string, error) {
	var res struct {
		SDKToken string `json:"sdkToken"`
	}
	e := h.postJSON(ctx, "/liveness-session", map[string]any{"userId": userID}, &res)
	return res.SDKToken, e
}

func (h HTTPFaceVerifier) VerifyLivenessAndCompare(ctx context.Context, sessionID string, avatarBytes, evidenceBytes []byte) (float64, string, error) {
	var res struct {
		Score       float64 `json:"score"`
		ProviderRef string  `json:"providerRef"`
	}
	e := h.postJSON(ctx, "/real-person", map[string]any{"sessionId": sessionID, "avatar": avatarBytes, "evidence": evidenceBytes}, &res)
	return res.Score, res.ProviderRef, e
}

func (h HTTPFaceVerifier) CompareFaces(ctx context.Context, avatarBytes, photoBytes []byte) (float64, error) {
	var res struct {
		Score float64 `json:"score"`
	}
	e := h.postJSON(ctx, "/compare", map[string]any{"avatar": avatarBytes, "photo": photoBytes}, &res)
	return res.Score, e
}

func NewFaceVerifier() (FaceVerifier, error) {
	switch os.Getenv("FACE_PROVIDER") {
	case "sandbox":
		return SandboxFaceVerifier{}, nil
	case "http":
		return HTTPFaceVerifier{}, nil
	default:
		return nil, unavailable()
	}
}

type POItem struct {
	Name      string
	Address   string
	City      string
	Latitude  float64
	Longitude float64
}

type LocationResolver interface {
	ReverseGeocode(ctx context.Context, lat, lng float64) (city, address string, err error)
	SearchPOI(ctx context.Context, keyword, city string, lat, lng float64, page, pageSize int) ([]POItem, int, error)
}

type SandboxLocationResolver struct{}

func cityByCoord(lat, lng float64) (string, string) {
	switch {
	case lat >= 30.8 && lat <= 31.6 && lng >= 121.0 && lng <= 122.0:
		return "上海市", "上海市黄浦区人民大道"
	case lat >= 39.4 && lat <= 40.5 && lng >= 115.8 && lng <= 117.2:
		return "北京市", "北京市朝阳区建国门外大街"
	case lat >= 29.8 && lat <= 30.6 && lng >= 119.8 && lng <= 120.7:
		return "杭州市", "杭州市西湖区文三路"
	case lat >= 22.4 && lat <= 22.9 && lng >= 113.7 && lng <= 114.6:
		return "深圳市", "深圳市南山区科技园"
	case lat >= 22.9 && lat <= 23.6 && lng >= 113.0 && lng <= 113.8:
		return "广州市", "广州市天河区珠江新城"
	case lat >= 30.3 && lat <= 31.0 && lng >= 103.6 && lng <= 104.5:
		return "成都市", "成都市锦江区春熙路"
	default:
		return "南京市", fmt.Sprintf("定位点(%.4f,%.4f)", lat, lng)
	}
}

func (SandboxLocationResolver) ReverseGeocode(_ context.Context, lat, lng float64) (string, string, error) {
	if os.Getenv("MAP_PROVIDER") != "sandbox" {
		return "", "", unavailable()
	}
	c, a := cityByCoord(lat, lng)
	return c, a, nil
}

func (SandboxLocationResolver) SearchPOI(_ context.Context, keyword, city string, lat, lng float64, page, pageSize int) ([]POItem, int, error) {
	if os.Getenv("MAP_PROVIDER") != "sandbox" {
		return nil, 0, unavailable()
	}
	if city == "" {
		city, _ = cityByCoord(lat, lng)
	}
	all := []POItem{
		{Name: city + "中心广场", Address: city + "核心商圈1号", City: city, Latitude: lat, Longitude: lng},
		{Name: city + "万象城", Address: city + "商业中心88号", City: city, Latitude: lat + 0.01, Longitude: lng + 0.01},
		{Name: city + "滨江公园", Address: city + "沿江大道18号", City: city, Latitude: lat - 0.01, Longitude: lng + 0.01},
		{Name: city + "文化艺术中心", Address: city + "文化路66号", City: city, Latitude: lat + 0.005, Longitude: lng - 0.008},
	}
	filtered := make([]POItem, 0, len(all))
	kw := strings.TrimSpace(keyword)
	for _, item := range all {
		if kw == "" || strings.Contains(item.Name, kw) || strings.Contains(item.Address, kw) {
			filtered = append(filtered, item)
		}
	}
	total := len(filtered)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start >= total {
		return []POItem{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return filtered[start:end], total, nil
}

type AMapLocationResolver struct{}

func (AMapLocationResolver) ReverseGeocode(ctx context.Context, lat, lng float64) (string, string, error) {
	key := os.Getenv("AMAP_WEB_KEY")
	if key == "" {
		return "", "", unavailable()
	}
	u := fmt.Sprintf("https://restapi.amap.com/v3/geocode/regeo?key=%s&location=%.6f,%.6f", url.QueryEscape(key), lng, lat)
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if e != nil {
		return "", "", e
	}
	resp, e := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if e != nil {
		return "", "", e
	}
	defer func() { _ = resp.Body.Close() }()
	var out struct {
		Status    string `json:"status"`
		Regeocode struct {
			FormattedAddress string `json:"formatted_address"`
			AddressComponent struct {
				Province string `json:"province"`
				City     any    `json:"city"`
			} `json:"addressComponent"`
		} `json:"regeocode"`
	}
	if e = json.NewDecoder(io.LimitReader(resp.Body, 32768)).Decode(&out); e != nil {
		return "", "", e
	}
	if out.Status != "1" {
		return "", "", unavailable()
	}
	city, ok := out.Regeocode.AddressComponent.City.(string)
	if !ok || city == "" {
		city = out.Regeocode.AddressComponent.Province
	}
	return city, out.Regeocode.FormattedAddress, nil
}

func (AMapLocationResolver) SearchPOI(ctx context.Context, keyword, city string, lat, lng float64, page, pageSize int) ([]POItem, int, error) {
	key := os.Getenv("AMAP_WEB_KEY")
	if key == "" {
		return nil, 0, unavailable()
	}
	q := url.Values{"key": {key}, "offset": {fmt.Sprintf("%d", pageSize)}, "page": {fmt.Sprintf("%d", page)}}
	endpoint := "https://restapi.amap.com/v3/place/around"
	if strings.TrimSpace(keyword) != "" {
		endpoint = "https://restapi.amap.com/v3/place/text"
		q.Set("keywords", keyword)
		if city != "" {
			q.Set("city", city)
		}
	} else {
		q.Set("location", fmt.Sprintf("%.6f,%.6f", lng, lat))
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if e != nil {
		return nil, 0, e
	}
	resp, e := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if e != nil {
		return nil, 0, e
	}
	defer func() { _ = resp.Body.Close() }()
	var out struct {
		Status string `json:"status"`
		Count  string `json:"count"`
		POIs   []struct {
			Name     string `json:"name"`
			Address  any    `json:"address"`
			Cityname string `json:"cityname"`
			Location string `json:"location"`
		} `json:"pois"`
	}
	if e = json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&out); e != nil {
		return nil, 0, e
	}
	if out.Status != "1" {
		return nil, 0, unavailable()
	}
	items := make([]POItem, 0, len(out.POIs))
	for _, p := range out.POIs {
		var pLat, pLng float64
		_, _ = fmt.Sscanf(p.Location, "%f,%f", &pLng, &pLat)
		addr, _ := p.Address.(string)
		items = append(items, POItem{Name: p.Name, Address: addr, City: p.Cityname, Latitude: pLat, Longitude: pLng})
	}
	var total int
	_, _ = fmt.Sscanf(out.Count, "%d", &total)
	return items, total, nil
}

func NewLocationResolver() (LocationResolver, error) {
	switch os.Getenv("MAP_PROVIDER") {
	case "sandbox":
		return SandboxLocationResolver{}, nil
	case "amap":
		return AMapLocationResolver{}, nil
	default:
		return nil, unavailable()
	}
}

type IPGeo interface {
	Lookup(ctx context.Context, ip string) (string, error)
}

type LocalIPGeo struct{}

func (LocalIPGeo) Lookup(_ context.Context, rawIP string) (string, error) {
	ip := net.ParseIP(strings.TrimSpace(rawIP))
	if ip == nil {
		return "未知", nil
	}
	if ip.IsLoopback() || ip.IsPrivate() {
		return "内网调试", nil
	}
	// Deterministic coarse province fallback for local mode when no external IP geo endpoint is wired.
	v4 := ip.To4()
	if v4 == nil {
		return "中国", nil
	}
	regions := []string{"北京", "上海", "广东", "浙江", "江苏", "四川", "湖北", "福建"}
	return regions[int(v4[0])%len(regions)], nil
}

type HTTPIPGeo struct{}

func (HTTPIPGeo) Lookup(ctx context.Context, rawIP string) (string, error) {
	ip := net.ParseIP(strings.TrimSpace(rawIP))
	if ip == nil || ip.IsLoopback() || ip.IsPrivate() {
		return "内网", nil
	}
	endpoint, key := os.Getenv("IP_GEO_ENDPOINT"), os.Getenv("IP_GEO_API_KEY")
	u, e := url.Parse(endpoint)
	if e != nil || u.Scheme != "https" || key == "" {
		return "", unavailable()
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(endpoint, "/")+"?ip="+url.QueryEscape(ip.String()), nil)
	if e != nil {
		return "", e
	}
	req.Header.Set("Authorization", "Bearer "+key)
	resp, e := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if e != nil {
		return "", e
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", unavailable()
	}
	var out struct {
		Province string `json:"province"`
		City     string `json:"city"`
	}
	if e = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&out); e != nil {
		return "", e
	}
	if out.Province != "" {
		return strings.TrimSuffix(strings.TrimSuffix(out.Province, "省"), "市"), nil
	}
	if out.City != "" {
		return strings.TrimSuffix(out.City, "市"), nil
	}
	return "未知", nil
}

func NewIPGeo() IPGeo {
	if os.Getenv("IP_GEO_PROVIDER") == "http" {
		return HTTPIPGeo{}
	}
	return LocalIPGeo{}
}

// HaversineKM computes great-circle distance in km rounded to 2 decimals.
func HaversineKM(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKM = 6371.0
	rad := func(deg float64) float64 { return deg * math.Pi / 180 }
	dLat := rad(lat2 - lat1)
	dLng := rad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rad(lat1))*math.Cos(rad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	km := earthRadiusKM * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return math.Round(km*100) / 100
}

type CityMeta struct {
	Code    string
	Name    string
	Initial string
}

// ChinaCities returns a curated nationwide A-Z city index directory.
func ChinaCities() []CityMeta {
	return []CityMeta{
		{Code: "340800", Name: "安庆市", Initial: "A"},
		{Code: "110100", Name: "北京市", Initial: "B"},
		{Code: "340300", Name: "蚌埠市", Initial: "B"},
		{Code: "500100", Name: "重庆市", Initial: "C"},
		{Code: "510100", Name: "成都市", Initial: "C"},
		{Code: "430100", Name: "长沙市", Initial: "C"},
		{Code: "220100", Name: "长春市", Initial: "C"},
		{Code: "320400", Name: "常州市", Initial: "C"},
		{Code: "210200", Name: "大连市", Initial: "D"},
		{Code: "441900", Name: "东莞市", Initial: "D"},
		{Code: "370500", Name: "东营市", Initial: "D"},
		{Code: "350100", Name: "福州市", Initial: "F"},
		{Code: "440600", Name: "佛山市", Initial: "F"},
		{Code: "440100", Name: "广州市", Initial: "G"},
		{Code: "520100", Name: "贵阳市", Initial: "G"},
		{Code: "450300", Name: "桂林市", Initial: "G"},
		{Code: "330100", Name: "杭州市", Initial: "H"},
		{Code: "340100", Name: "合肥市", Initial: "H"},
		{Code: "230100", Name: "哈尔滨市", Initial: "H"},
		{Code: "460100", Name: "海口市", Initial: "H"},
		{Code: "441300", Name: "惠州市", Initial: "H"},
		{Code: "370100", Name: "济南市", Initial: "J"},
		{Code: "330400", Name: "嘉兴市", Initial: "J"},
		{Code: "330700", Name: "金华市", Initial: "J"},
		{Code: "530100", Name: "昆明市", Initial: "K"},
		{Code: "620100", Name: "兰州市", Initial: "L"},
		{Code: "410300", Name: "洛阳市", Initial: "L"},
		{Code: "320100", Name: "南京市", Initial: "N"},
		{Code: "330200", Name: "宁波市", Initial: "N"},
		{Code: "360100", Name: "南昌市", Initial: "N"},
		{Code: "450100", Name: "南宁市", Initial: "N"},
		{Code: "320600", Name: "南通市", Initial: "N"},
		{Code: "370200", Name: "青岛市", Initial: "Q"},
		{Code: "350500", Name: "泉州市", Initial: "Q"},
		{Code: "310100", Name: "上海市", Initial: "S"},
		{Code: "440300", Name: "深圳市", Initial: "S"},
		{Code: "320500", Name: "苏州市", Initial: "S"},
		{Code: "210100", Name: "沈阳市", Initial: "S"},
		{Code: "130100", Name: "石家庄市", Initial: "S"},
		{Code: "460200", Name: "三亚市", Initial: "S"},
		{Code: "120100", Name: "天津市", Initial: "T"},
		{Code: "140100", Name: "太原市", Initial: "T"},
		{Code: "331000", Name: "台州市", Initial: "T"},
		{Code: "420100", Name: "武汉市", Initial: "W"},
		{Code: "320200", Name: "无锡市", Initial: "W"},
		{Code: "330300", Name: "温州市", Initial: "W"},
		{Code: "650100", Name: "乌鲁木齐市", Initial: "W"},
		{Code: "610100", Name: "西安市", Initial: "X"},
		{Code: "350200", Name: "厦门市", Initial: "X"},
		{Code: "320300", Name: "徐州市", Initial: "X"},
		{Code: "370600", Name: "烟台市", Initial: "Y"},
		{Code: "321000", Name: "扬州市", Initial: "Y"},
		{Code: "410100", Name: "郑州市", Initial: "Z"},
		{Code: "440400", Name: "珠海市", Initial: "Z"},
		{Code: "442000", Name: "中山市", Initial: "Z"},
	}
}
