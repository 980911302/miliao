package cmd_test

import (
	"testing"

	_ "server/internal/logic"

	"github.com/stretchr/testify/require"

	"server/internal/cmd"
	"server/internal/consts"
)

func TestOpenAPIAndErrCodes(t *testing.T) {
	require.Equal(t, 0, consts.CodeOK.Code())
	require.Equal(t, 10901, consts.ErrBlockedByPeer.Code())

	s := cmd.NewServer()
	require.NotNil(t, s)
	require.Equal(t, "觅聊（MiLiao）后端 API 契约", s.GetOpenApi().Info.Title)
}
