package desensitize

import (
	"fmt"
	"regexp"
	"strings"
)

// ChineseName 中文名脱敏
func ChineseName(name string) string {
	runes := []rune(name)
	if len(runes) >= 2 {
		return string(runes[0]) + strings.Repeat("*", len(runes)-1)
	}
	return name
}

// BankCard 银行账户
func BankCard(card string) string {
	// 统一处理为无空格格式
	cleaned := strings.ReplaceAll(card, " ", "")
	// 保留前4后4，中间用4组****分隔
	if len(cleaned) >= 8 {
		return fmt.Sprintf("%s****%s",
			cleaned[:4],
			cleaned[len(cleaned)-4:])
	}
	// 不足8位全隐藏
	return "**** ****"
}

// Mobile 手机号码
func Mobile(mobile string) string {
	// 移除所有非数字字符（如空格、横线等）
	cleaned := regexp.MustCompile(`[^\d]`).ReplaceAllString(mobile, "")

	// 验证是否为有效中国大陆手机号（11位且1开头）
	if isValidChineseMobile(cleaned) {
		// 格式：138****1234
		return fmt.Sprintf("%s****%s", cleaned[:3], cleaned[7:])
	}

	length := len(cleaned)
	if length <= 5 {
		return strings.Repeat("*", length) // 过短号码全隐藏
	}

	// 保留前3位和后2位
	return fmt.Sprintf("%s%s%s",
		cleaned[:3],
		strings.Repeat("*", length-5),
		cleaned[length-2:],
	)
}

// 验证中国大陆手机号（严谨版）
func isValidChineseMobile(s string) bool {
	if len(s) != 11 {
		return false
	}
	matched, _ := regexp.MatchString(`^1[3-9]\d{9}$`, s)
	return matched
}
