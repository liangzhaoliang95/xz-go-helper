/**
 * @author  zhaoliang.liang
 * @date  2026/6/21 13:26
 */

package regexp

import (
	"math/rand"
	"regexp"
	"strconv"

	"github.com/sohaha/zlsgo/zvalid"
)

// 正则检查是否是手机号
func IsMobile(mobile string) bool {
	_, err := zvalid.Text(mobile, "手机号").Required("不能空值").IsMobile("手机号格式不正确").String()
	if err != nil {
		return false
	}
	return true
}

func IsMd5(str string) bool {
	return regexp.MustCompile(`^[a-f0-9]{32}$`).MatchString(str)
}

func IsEmail(mail string) bool {
	_, err := zvalid.Text(mail, "邮箱").Required("不能空值").IsMail("邮箱格式不正确").String()
	if err != nil {
		return false
	}
	return true
}

// 随机生成6位数字验证码
func GenerateSmsCode() string {
	return strconv.Itoa(rand.Intn(899999) + 100000)
}
