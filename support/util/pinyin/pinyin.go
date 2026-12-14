package pinyin

import (
	"regexp"
	"strings"

	"github.com/mozillazg/go-pinyin"
)

var pinyinArgs = pinyin.NewArgs()
var pattern = `([\p{Han}]+)`

func GetPinyin(str string) string {
	// 防止特殊字符
	reg := regexp.MustCompile(`[^\p{L}]`)
	str = reg.ReplaceAllString(str, "")
	a := pinyin.NewArgs()
	a.Separator = ""
	a.Fallback = func(r rune, a pinyin.Args) []string {
		return []string{string(r)}
	}
	result := pinyin.Slug(str, a)
	return result
}

// ConvertAbbreviationChinese 转中文缩写 比如 aa李欣洋 -> aa lxy
func ConvertAbbreviationChinese(s string) string {
	if len(s) == 0 {
		return ""
	}
	reg := regexp.MustCompile(pattern)
	matches := reg.FindAllString(s, -1)
	for _, match := range matches {
		newMatch := getChineseAbbreviation(match)
		s = strings.ReplaceAll(s, match, " "+newMatch+" ")
	}
	return strings.Trim(s, " ")
}

// getAbbreviation 李欣洋 -> lxy
func getChineseAbbreviation(s string) string {
	s = convertToPinyin(s)
	words := strings.Split(s, " ")
	abbreviation := ""
	for _, word := range words {
		if len(word) > 0 {
			abbreviation += string(word[0])
		}
	}
	return abbreviation
}

// convertToPinyin 李欣洋 -> li xin yang
func convertToPinyin(s string) string {
	pinyinSlice := pinyin.LazyPinyin(s, pinyinArgs)
	pinyin := strings.Join(pinyinSlice, " ")
	return pinyin
}
