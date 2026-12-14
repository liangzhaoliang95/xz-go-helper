/**
 * @author  zhaoliang.liang
 * @date  2026/6/18 15:28
 */

package database

import "strings"

func LeftLike(word string) string {
	return EscapeLike("%", "", word)
}

func RightLike(word string) string {
	return EscapeLike("", "%", word)
}

func AllLike(word string) string {
	return EscapeLike("%", "%", word)
}

// https://github.com/go-gorm/gorm/issues/5828
// According to #5828 (comment) GORM doesn't allow searching using literal % nor _ in SQL like queries.
func EscapeLike(left, right, word string) string {
	var n int
	for i := range word {
		if c := word[i]; c == '%' || c == '_' || c == '\\' {
			n++
		}
	}
	// No characters to escape.
	if n == 0 {
		return left + word + right
	}
	var b strings.Builder
	b.Grow(len(word) + n)
	for _, c := range word {
		if c == '%' || c == '_' || c == '\\' {
			b.WriteByte('\\')
		}
		b.WriteRune(c)
	}
	return left + b.String() + right
}
