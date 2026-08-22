package service

import (
	"encoding/json"
	"strings"

	"city-generator/internal/model"
)

// lockableModules 列出所有支持锁定 / 重生成的模块，以规范化键表示。
// 它是锁定语义与重生成语义之间唯一的标识真源：保存锁定状态与
// 判断重生成是否被锁定都基于此表导出的同一规范键。
var lockableModules = []string{
	"overview", "history", "geography", "districts", "landmarks",
	"residents", "economy", "transport", "social_classes",
	"current_conflicts", "atmosphere",
}

var lockableSet = func() map[string]bool {
	m := make(map[string]bool, len(lockableModules))
	for _, k := range lockableModules {
		m[k] = true
	}
	return m
}()

// moduleKey 将任意形式的模块标识统一为标准的 lower_snake_case 键。
// 锁定字段保存与重生成判断都先经过此归一化，避免空白、大小写、
// 驼峰式命名等表示差异导致保护语义被绕过。
//
// 归一化规则：去除首尾空白；按大小写边界与下划线拆分词元；
// 各词元转小写后以单下划线连接。例：
//
//	"Overview"          -> "overview"
//	"SocialClasses"     -> "social_classes"
//	" social_classes "  -> "social_classes"
//	"SOCIAL_CLASSES"    -> "social_classes"
//	"social__classes"   -> "social_classes"
//	"  "                -> ""
func moduleKey(module string) string {
	module = strings.TrimSpace(module)
	if module == "" {
		return ""
	}
	// 先把下划线当作分隔符，统一为空白，便于后续按大小写边界拆分。
	s := strings.ReplaceAll(module, "_", " ")
	// 在大小写边界插入空白：camelCase / PascalCase -> camel case
	s = splitOnCaseBoundaries(s)
	// 全部小写后按空白切分，丢弃空词元（来自连续分隔符或多余空白）
	tokens := strings.Fields(strings.ToLower(s))
	return strings.Join(tokens, "_")
}

// splitOnCaseBoundaries 在相邻的小写->大写字母边界插入空白，
// 例如 "SocialClasses" -> "Social Classes"。对纯小写/带分隔符的输入无副作用。
func splitOnCaseBoundaries(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if i > 0 && isUpper(r) && isLower(runes[i-1]) {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func isUpper(r rune) bool { return r >= 'A' && r <= 'Z' }
func isLower(r rune) bool { return (r >= 'a' && r <= 'z') || r >= 128 }

// isLockable 判断归一化后的模块键是否属于可锁定/可重生成的模块集合。
func isLockable(module string) bool {
	return lockableSet[moduleKey(module)]
}

// isLocked 判断模块是否处于锁定状态。module 与 LockedFields 内的条目
// 都先经 moduleKey 归一化后再比较，从而表示差异不会绕过保护。
func isLocked(c *model.City, module string) bool {
	if c.LockedFields == "" {
		return false
	}
	target := moduleKey(module)
	if target == "" {
		return false
	}
	var locked []string
	if err := json.Unmarshal([]byte(c.LockedFields), &locked); err != nil {
		return false
	}
	for _, f := range locked {
		if moduleKey(f) == target {
			return true
		}
	}
	return false
}
