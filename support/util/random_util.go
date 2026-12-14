package util

import (
	"math/rand"
	"strconv"
	"time"
)

func init() {
	seed := time.Now().Unix()
	rand.Seed(seed)
}

func RandomNum(min, max int) int {
	return min + rand.Intn(max-min+1)
}

// 随机生成6位数字验证码
func GenerateSmsCode() string {
	return strconv.Itoa(rand.Intn(899999) + 100000)
}
