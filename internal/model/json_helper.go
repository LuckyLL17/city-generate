package model

import "encoding/json"

// ToJSON 将任意值序列化为 JSON 文本；失败返回空串。
// 供 service 与 repository 共用，确保各处 JSON 编解码一致。
func ToJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

// DecodeNotes 从 JSON 文本还原备注集合；空串或解析失败返回 nil。
func DecodeNotes(s string) []Note {
	if s == "" {
		return nil
	}
	var out []Note
	_ = json.Unmarshal([]byte(s), &out)
	return out
}
