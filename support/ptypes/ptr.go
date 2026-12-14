/**
 * @author  zhaoliang.liang
 * @date  2025/7/29 13:10
 */

package ptypes

func Ptr[T any](v T) *T {
	return &v
}

func GetDefaultValue[T any](a *T) T {
	if a == nil {
		return *new(T)
	}
	return *a
}
