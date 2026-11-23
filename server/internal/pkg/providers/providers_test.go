package providers

import (
	"context"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestSensitiveWords(t *testing.T) {
	require.Equal(t, "你好****世界", Filter("你好敏感词库世界", "敏感,感词库"))
	require.Equal(t, "普通消息", Filter("普通消息", ","))
	require.Equal(t, "***", Filter("aba", "ab,ba"))
}
func TestModerationFailsClosed(t *testing.T) {
	t.Setenv("MODERATION_PROVIDER", "")
	_, e := NewModeration()
	require.Error(t, e)
	safe, e := (SandboxModeration{}).CheckImage(context.Background(), []byte("invalid"))
	require.Error(t, e)
	require.False(t, safe)
	t.Setenv("MODERATION_PROVIDER", "sandbox")
	safe, e = (SandboxModeration{}).CheckImage(context.Background(), []byte("invalid"))
	require.NoError(t, e)
	require.False(t, safe)
}
