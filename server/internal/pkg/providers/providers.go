package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"server/internal/consts"
	"strconv"
	"strings"
	"time"
)

type SMSRequest struct{ Phone, Code, SignName, TemplateCode string }
type SMS interface {
	Send(context.Context, SMSRequest) error
}
type ObjectStorage interface {
	PresignPut(context.Context, string, string, int64) (string, error)
	PresignGet(context.Context, string) (string, error)
	Stat(context.Context, string) (int64, string, error)
	Open(context.Context, string) (io.ReadCloser, error)
	Put(context.Context, string, io.Reader, int64, string) error
}
type Moderation interface {
	CheckImage(context.Context, []byte) (bool, error)
}
type FrameExtractor interface {
	Extract(context.Context, []byte) ([]byte, error)
}

func unavailable() error { return gerror.NewCode(consts.ErrProviderUnavailable) }

type LocalSMS struct{}

func (LocalSMS) Send(ctx context.Context, r SMSRequest) error {
	if os.Getenv("SMS_PROVIDER") != "local" {
		return unavailable()
	}
	// Deliberately opt-in local delivery inbox; never return SMS codes in HTTP responses.
	_, err := g.Redis().Do(ctx, "SET", "miliao:local_sms:"+r.Phone, r.Code, "EX", 300)
	return err
}
func NewSMS() (SMS, error) {
	switch os.Getenv("SMS_PROVIDER") {
	case "local":
		return LocalSMS{}, nil
	case "aliyun":
		return AliyunSMS{}, nil
	default:
		return nil, unavailable()
	}
}

type MinIO struct {
	Client *minio.Client
	Bucket string
}

func NewStorage() (*MinIO, error) {
	endpoint := os.Getenv("MINIO_ENDPOINT")
	if endpoint == "" {
		endpoint = "127.0.0.1:" + env("MINIO_API_PORT", "9000")
	}
	user, pass := os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY")
	if user == "" {
		user = os.Getenv("MINIO_ROOT_USER")
	}
	if pass == "" {
		pass = os.Getenv("MINIO_ROOT_PASSWORD")
	}
	bucket := os.Getenv("MINIO_BUCKET")
	if user == "" || pass == "" || bucket == "" {
		return nil, unavailable()
	}
	c, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(user, pass, ""), Secure: os.Getenv("MINIO_SECURE") == "true"})
	if err != nil {
		return nil, err
	}
	return &MinIO{Client: c, Bucket: bucket}, nil
}
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func (s *MinIO) PresignPut(ctx context.Context, key, contentType string, size int64) (string, error) {
	u, e := s.Client.PresignHeader(ctx, http.MethodPut, s.Bucket, key, 5*time.Minute, url.Values{}, http.Header{"Content-Type": []string{contentType}, "Content-Length": []string{strconv.FormatInt(size, 10)}})
	if e != nil {
		return "", e
	}
	return u.String(), nil
}
func (s *MinIO) PresignGet(ctx context.Context, key string) (string, error) {
	u, e := s.Client.PresignedGetObject(ctx, s.Bucket, key, 5*time.Minute, nil)
	if e != nil {
		return "", e
	}
	return u.String(), nil
}
func (s *MinIO) Stat(ctx context.Context, key string) (int64, string, error) {
	o, e := s.Client.StatObject(ctx, s.Bucket, key, minio.StatObjectOptions{})
	return o.Size, o.ContentType, e
}
func (s *MinIO) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.Client.GetObject(ctx, s.Bucket, key, minio.GetObjectOptions{})
}
func (s *MinIO) Put(ctx context.Context, key string, r io.Reader, n int64, ct string) error {
	_, e := s.Client.PutObject(ctx, s.Bucket, key, r, n, minio.PutObjectOptions{ContentType: ct})
	return e
}

// SandboxModeration is an explicitly enabled test adapter, never a production safety claim.
type SandboxModeration struct{}

func (SandboxModeration) CheckImage(_ context.Context, b []byte) (bool, error) {
	if os.Getenv("MODERATION_PROVIDER") != "sandbox" {
		return false, unavailable()
	}
	ct := http.DetectContentType(b)
	return (ct == "image/png" || ct == "image/jpeg") && !bytes.Contains(b, []byte("MILIAO_UNSAFE_FIXTURE")), nil
}

type HTTPModeration struct{}

func (HTTPModeration) CheckImage(ctx context.Context, b []byte) (bool, error) {
	endpoint, key := os.Getenv("MODERATION_ENDPOINT"), os.Getenv("MODERATION_API_KEY")
	u, e := url.Parse(endpoint)
	if e != nil || u.Scheme != "https" || key == "" {
		return false, unavailable()
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if e != nil {
		return false, e
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", http.DetectContentType(b))
	resp, e := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if e != nil {
		return false, e
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return false, unavailable()
	}
	var result struct {
		Safe bool `json:"safe"`
	}
	if e = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&result); e != nil {
		return false, e
	}
	return result.Safe, nil
}
func NewModeration() (Moderation, error) {
	switch os.Getenv("MODERATION_PROVIDER") {
	case "sandbox":
		return SandboxModeration{}, nil
	case "http":
		return HTTPModeration{}, nil
	default:
		return nil, unavailable()
	}
}

type FFmpeg struct{}

func (FFmpeg) Extract(ctx context.Context, video []byte) ([]byte, error) {
	binary := env("FFMPEG_BIN", "ffmpeg")
	dir, e := os.MkdirTemp("", "miliao-frame-")
	if e != nil {
		return nil, e
	}
	defer func() { _ = os.RemoveAll(dir) }()
	in, out := filepath.Join(dir, "video.mp4"), filepath.Join(dir, "cover.jpg")
	if e = os.WriteFile(in, video, 0o600); e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// Protocol whitelist keeps untrusted media from referencing network resources.
	cmd := exec.CommandContext(ctx, binary, "-v", "error", "-nostdin", "-protocol_whitelist", "file,pipe", "-i", in, "-frames:v", "1", "-vf", "scale=640:-2", "-y", out)
	if e = cmd.Run(); e != nil {
		return nil, fmt.Errorf("extract video frame: %w", e)
	}
	return os.ReadFile(out)
}

// Filter replaces longest matching terms first, preserving Unicode boundaries.
func Filter(text, keywords string) string {
	words := strings.FieldsFunc(keywords, func(r rune) bool { return r == ',' || r == '，' || r == '\n' })
	// Match against the original text so replacements cannot hide overlapping terms.
	runes := []rune(text)
	mask := make([]bool, len(runes))
	for _, word := range words {
		w := []rune(strings.TrimSpace(word))
		if len(w) == 0 {
			continue
		}
		for i := 0; i+len(w) <= len(runes); i++ {
			if string(runes[i:i+len(w)]) == string(w) {
				for j := i; j < i+len(w); j++ {
					mask[j] = true
				}
			}
		}
	}
	for i, v := range mask {
		if v {
			runes[i] = '*'
		}
	}
	return string(runes)
}
