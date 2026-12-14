package ptypes

import (
	"errors"
	"unicode"

	"github.com/mozillazg/go-pinyin"
)

// 该比较函数实现，使用了融课中英文特殊字符排序通用规则
// 特殊字符 < 数字(0-9) < 英文字母(按AaBb...) < 中文字符(按中文拼音首字母a-z)

// CompareString
//
// @Description: 比较字符串的先后大小
//
// 比较的规则与CompareRune相同
//
// @param a
// @param b
// @return int32
func CompareString(a string, b string) int32 {
	aRune := []rune(a)
	bRune := []rune(b)
	rangeLen := len(aRune)
	if rangeLen > len(bRune) {
		rangeLen = len(bRune)
	}
	for i := 0; i < rangeLen; i++ {
		aRuneEle := aRune[i]
		bRuneEle := bRune[i]
		cRes := CompareRune(aRuneEle, bRuneEle)
		if cRes == 0 {
			continue
		} else {
			return cRes
		}
	}
	return int32(len(aRune) - len(bRune))
}

var pinyinArgs = pinyin.NewArgs()

// CompareRune 比较a b的大小 ,如果是a<b，返回负数，a>b，返回正数，a=b，返回0
// 特殊字符 < 数字(0-9) < 英文字母(按AaBb...) < 中文字符(按中文拼音首字母a-z)
func CompareRune(a rune, b rune) int32 {
	aCategory := GetRuneCategory(a)
	bCategory := GetRuneCategory(b)
	if aCategory != bCategory {
		return int32(aCategory - bCategory)
	}

	if IsUnique(a) && IsUnique(b) {
		// a，b类别不相同
		return a - b
	}
	// a，b类别相同
	if aCategory == RuneLevel_Unique {
		return a - b
	}
	if aCategory == RuneLevel_Digit {
		return a - b
	}
	if aCategory == RuneLevel_AsciiLetter {
		// 如果
		if a == b {
			return 0
		}
		// 判断是否为同一个的字母（大小写不同）
		aLower := unicode.ToLower(a)
		bLower := unicode.ToLower(b)
		if aLower == bLower {
			// 如果是，那么大写字母顺序更小,
			if unicode.IsLower(b) {
				return -1
			} else {
				return 1
			}
		} else {
			// 不是同一个字母，就按字母先后顺序
			return aLower - bLower
		}
	}
	// 获取拼音首字母
	aPinyinFirstRune, _ := getFirstLetter4HanPinyin(a)
	bPinyinFirstRune, _ := getFirstLetter4HanPinyin(b)
	return aPinyinFirstRune - bPinyinFirstRune
}

const (
	RuneLevel_Unique      = 0
	RuneLevel_Digit       = 1
	RuneLevel_AsciiLetter = 2
	RuneLevel_HanLetter   = 3
)

func GetRuneCategory(r rune) int {
	if isDigit(r) {
		return RuneLevel_Digit
	} else if isAsciiLetter(r) {
		return RuneLevel_AsciiLetter
	} else if isHanLetter(r) {
		return RuneLevel_HanLetter
	} else {
		return RuneLevel_Unique
	}
}
func IsUnique(r rune) bool {
	return !isDigit(r) && !isAsciiLetter(r) && !isHanLetter(r)
}
func isDigit(r rune) bool {
	return unicode.IsDigit(r)
}
func isAsciiLetter(r rune) bool {
	return ('A' <= r && r <= 'Z') || ('a' <= r && r <= 'z')
}

func isHanLetter(r rune) bool {
	isHan := unicode.Is(unicode.Scripts["Han"], r)
	return isHan
}

// 获取拼音的首字母
// 比如 ‘你’ 的拼音是ni，那么返回就是 n
func getFirstLetter4HanPinyin(r rune) (rune, error) {
	aPinyin := pinyin.SinglePinyin(r, pinyinArgs)
	if len(aPinyin) > 0 {
		firstPinyin := aPinyin[0]
		if len(firstPinyin) > 0 {
			for _, aRune := range firstPinyin {
				return aRune, nil
			}
		} else {
			return 0, errors.New("failed")
		}
	}
	return 0, errors.New("failed")
}
