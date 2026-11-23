package cmd

import (
	"bytes"
	"encoding/json"
	"github.com/gogf/gf/v2/net/goai"
)

// FinalizeOpenAPI corrects GoFrame's []byte inference for json.RawMessage and
// describes the callback's plain text acknowledgment. Business schemas originate
// exclusively from api Req/Res; this adapter handles transport representations.
func FinalizeOpenAPI(oai *goai.OpenApiV3) {
	jsonValue := func(desc string) goai.SchemaRef {
		return goai.SchemaRef{Value: &goai.Schema{Description: desc, OneOf: goai.SchemaRefs{
			{Value: &goai.Schema{Type: "boolean"}}, {Value: &goai.Schema{Type: "integer"}}, {Value: &goai.Schema{Type: "string"}}, {Value: &goai.Schema{Type: "array", Items: &goai.SchemaRef{Value: &goai.Schema{Type: "string"}}}}, {Value: &goai.Schema{Type: "object"}},
		}}}
	}
	for _, name := range []string{"server.api.admin.v1.UpdateConfigReq", "server.api.shared.ConfigEntry"} {
		if ref := oai.Components.Schemas.Get(name); ref != nil && ref.Value != nil {
			ref.Value.Properties.Set("value", jsonValue("配置键对应的布尔值、整数、字符串、字符串数组或短信模板对象"))
		}
	}
	if p, ok := oai.Paths["/callback/v1/alipay"]; ok && p.Post != nil {
		p.Post.Responses = goai.Responses{"200": {Value: &goai.Response{Description: "仅验签和核销成功返回success，失败返回fail；当前支付业务占位一律fail", Content: goai.Content{"text/plain": goai.MediaType{Schema: &goai.SchemaRef{Value: &goai.Schema{Type: "string", Enum: []any{"success", "fail"}}}}}}}}
	}
}

// MarshalContract normalizes GoFrame insertion-ordered schemas for stable client
// hashes and review diffs. JSON numbers retain their original representation.
func MarshalContract(oai *goai.OpenApiV3) ([]byte, error) {
	raw, err := json.Marshal(oai)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var document any
	if err = decoder.Decode(&document); err != nil {
		return nil, err
	}
	return json.MarshalIndent(document, "", "  ")
}
