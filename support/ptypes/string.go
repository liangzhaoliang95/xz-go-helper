/**
 * @author  zhaoliang.liang
 * @date  2026/6/21 13:33
 */

package ptypes

import (
	"strings"
	"unicode/utf8"
)

// 判断参数是否为空
func CheckBlank(param *string) bool {
	if param == nil || len(*param) == 0 {
		return true
	}
	return false
}

// IsBlank 字符串指针判空
func IsBlank(str *string) bool {
	if str == nil {
		return true
	} else if len(strings.TrimSpace(*str)) == 0 {
		return true
	}
	return false
}

// 中文和字母长度校验保持一致
func Len(s string) int {
	return utf8.RuneCountInString(s)
}
