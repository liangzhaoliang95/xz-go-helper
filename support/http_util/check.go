/**
 * @author  zhaoliang.liang
 * @date  2026/6/21 13:27
 */

package http_util

import (
	"fmt"
	"regexp"
)

// IsValidURL 检查链接是否符合要求
func IsValidURL(input string) bool {
	// 首先检查长度是否超过500个字符
	if len(input) > 500 {
		return false
	}

	// 使用正则表达式检查URL是否以http://或https://开头
	regex := `^(http://|https://)`
	matched, err := regexp.MatchString(regex, input)
	if err != nil {
		// 错误处理（在实际应用中你应该更细致地处理错误）
		fmt.Println("Error while matching regex:", err)
		return false
	}

	return matched
}
