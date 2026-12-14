package util

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// 由于strconv.FormatFloat参数较多，所以写了个简化版的
// 转换后的字符串是原来浮点数的10进制的形式，精度和实际保持一致
// 7.2=>7.2
// 7.2000=>7.2
func ConvFloat2String(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func EncryptKey(key string) string {
	if len(key) < 10 {
		return "****"
	} else {
		return key[:3] + "****" + key[len(key)-3:]
	}
}
func CutString(s, sep string) (before, after string, found bool) {
	if i := strings.Index(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}
	return s, "", false
}

func CutBytes(s, sep []byte) (before, after []byte, found bool) {
	if i := bytes.Index(s, sep); i >= 0 {
		return s[:i], s[i+len(sep):], true
	}
	return s, nil, false
}

func String2Clusters(str string) []string {
	clusters := make([]string, 0, len(str))
	gr := uniseg.NewGraphemes(str)
	for gr.Next() {
		s := gr.Str()
		if s == "\r\n" {
			clusters = append(clusters, string(s[0]), string(s[1]))
		} else {
			clusters = append(clusters, s)
		}
	}
	return clusters
}

func Clusters2String(clusters []string) string {
	return strings.Join(clusters, "")
}

func SliceConvString2Int64(data []string) ([]int64, error) {
	if len(data) == 0 {
		return make([]int64, 0), nil
	}
	res := make([]int64, len(data))
	for i, d := range data {
		a, err := strconv.ParseInt(d, 10, 64)
		if err != nil {
			return nil, err
		}
		res[i] = a
	}
	return res, nil
}

const char = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// RandChar 随机生成指定长度的字符串
func RandChar(size int) string {
	rand.NewSource(time.Now().UnixNano()) // 产生随机种子
	var s bytes.Buffer
	for i := 0; i < size; i++ {
		s.WriteByte(char[rand.Int63()%int64(len(char))])
	}
	return s.String()
}

func CheckStringOrNilPointer(value any) (string, bool) {
	switch v := value.(type) {
	case string:
		if len(v) > 0 {
			return v, true
		}
	case *string:
		if v != nil && len(*v) > 0 {
			return *v, true
		}
	default:
		break
	}

	return "", false
}

func Len(s string) int {
	return utf8.RuneCountInString(s)
}

const upperLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// GenerateRandomString 生成指定长度的大写字母随机字符串
func GenerateRandomString(length int) string {
	rand.Seed(time.Now().UnixNano())
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		result[i] = upperLetters[rand.Intn(len(upperLetters))]
	}
	return string(result)
}

func StringToUniqueHash(s string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return h.Sum64()
}

func SubString(str string, subLength int) string {

	// 获取字符串的长度
	length := len(str)

	// 检查字符串长度是否大于等于4
	if length >= subLength {
		// 使用切片操作截取字符串的后四位
		return str[length-subLength:]
	} else {
		return str
	}
}

// 保留两位小数
func Decimal(a int64, b int64) string {
	if b == 0 {
		return "0%"
	}
	result := float64(a) / float64(b) * 100

	// 使用 fmt.Sprintf 保留两位小数
	resultStr := fmt.Sprintf("%.2f%%", result)
	return resultStr
}

func calcUnit(value float64, base float64, precision int, units []string) string {
	if value < base {
		return fmt.Sprintf("%.*f %s", precision, value, units[0])
	}
	exp := int(math.Log(value) / math.Log(base))
	unit := units[exp]
	result := value / math.Pow(base, float64(exp))
	return fmt.Sprintf("%.*f %s", precision, result, unit)
}

// FormatterFileSizeUnit 格式化单位
func FormatterFileSizeUnit(value float64, precision int) string {
	return calcUnit(value, 1024, precision, []string{"B", "KB", "MB", "GB"})
}
