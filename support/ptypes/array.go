/**
 * @author  zhaoliang.liang
 * @date  2023/5/15 20:22
 */

package ptypes

/*使用泛型,检查数组是否包含指定*/
/*需要用到泛型*/
func ArrayInclude[T comparable](arr []T, item T) bool {
	for _, v := range arr {
		if v == item {
			return true
		}
	}
	return false
}

// 返回 只有data1中有的数据
func GetDifference(data1 []int64, data2 []int64) []int64 {
	index := make(map[int64]bool, len(data1))
	for _, v := range data1 {
		index[v] = true
	}
	for _, v := range data2 {
		index[v] = false
	}
	res := make([]int64, 0, len(data1))
	for i, b := range index {
		if b {
			res = append(res, i)
		}
	}
	return res
}

// 数组去重,支持泛型
func RemoveDuplicateElement[k comparable](arr []k) []k {
	result := make([]k, 0, len(arr))
	temp := map[k]struct{}{}
	for _, item := range arr {
		l := len(temp)
		temp[item] = struct{}{}
		if len(temp) != l {
			result = append(result, item)
		}
	}
	return result
}

// 数组转字符串,指定连接符号
func ArrayToString(array []string, separator string) string {
	if len(array) == 0 {
		return ""
	}
	var result string
	for _, v := range array {
		result += v + separator
	}
	return result[:len(result)-1]
}

// 数组检查是否包含指定元素
func ArrayContains[T comparable](
	array []T,
	element T,
) bool {
	for _, v := range array {
		if v == element {
			return true
		}
	}
	return false
}

/*数组去重*/
func ArrayUnique[T comparable](
	array []T,
) []T {
	var result []T
	for _, v := range array {
		if !ArrayContains(result, v) {
			result = append(result, v)
		}
	}
	return result
}

/*获取两个数组交集*/
func GetIntersection[T comparable](
	slice1, slice2 []T,
) []T {
	intersection := []T{}
	elementExists := make(map[T]bool)

	for _, num := range slice1 {
		elementExists[num] = true
	}

	for _, num := range slice2 {
		if elementExists[num] {
			intersection = append(intersection, num)
		}
	}

	return intersection
}
