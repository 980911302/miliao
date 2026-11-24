package identity

import "context"

type key struct{}
type ipKey struct{}
type alipayFormKey struct{}

type Principal struct {
	ID           int64
	Audience     string
	TokenVersion int
	DeviceID     string
	Permissions  []string
	ClientIP     string
}

func With(ctx context.Context, p Principal) context.Context { return context.WithValue(ctx, key{}, p) }
func From(ctx context.Context) Principal                    { p, _ := ctx.Value(key{}).(Principal); return p }

func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, ipKey{}, ip)
}

func ClientIP(ctx context.Context) string {
	if p := From(ctx); p.ClientIP != "" {
		return p.ClientIP
	}
	if ip, _ := ctx.Value(ipKey{}).(string); ip != "" {
		return ip
	}
	return ""
}

func WithCallbackForm(ctx context.Context, form map[string]string) context.Context {
	return context.WithValue(ctx, alipayFormKey{}, form)
}

func CallbackForm(ctx context.Context) map[string]string {
	m, _ := ctx.Value(alipayFormKey{}).(map[string]string)
	return m
}
