package configcenter

import (
	"encoding/json"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestConfigTypesAndBounds(t *testing.T) {
	tests := []struct {
		key, value string
		valid      bool
	}{
		{"app.vxAuthority", "true", true}, {"app.vxAuthority", `"true"`, false}, {"app.videoFileSize", "0", false}, {"app.videoFileSize", "50", true}, {"app.videoFileSize", "1025", false}, {"app.user.score", "101", false}, {"app.user.score", "80", true}, {"app.user.score", "80.5", false}, {"app.user.occupation", `["工程师"]`, true}, {"app.user.portrait", `[1]`, false}, {"app.user.portrait", `[""]`, false}, {"app.payChannel", `"alipay"`, true}, {"app.payChannel", `"invalid"`, false}, {"app.smsTemplate", `{"signName":"觅聊","templateCode":"test"}`, true}, {"app.smsTemplate", `false`, false}, {"app.notice", "null", false}, {"sys.version", `""`, false}, {"not.registered", "1", false},
	}
	for _, tt := range tests {
		t.Run(tt.key+tt.value, func(t *testing.T) {
			e := Validate(tt.key, json.RawMessage(tt.value))
			if tt.valid {
				require.NoError(t, e)
			} else {
				require.Error(t, e)
			}
		})
	}
}
