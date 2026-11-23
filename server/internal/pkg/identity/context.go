package identity

import "context"

type key struct{}
type Principal struct {
	ID           int64
	Audience     string
	TokenVersion int
	DeviceID     string
	Permissions  []string
}

func With(ctx context.Context, p Principal) context.Context { return context.WithValue(ctx, key{}, p) }
func From(ctx context.Context) Principal                    { p, _ := ctx.Value(key{}).(Principal); return p }
