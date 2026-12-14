package util

import "path"

func GetPathSuffix(pathStr string) string {
	imgType := path.Ext(pathStr)
	if len(imgType) > 0 {
		if imgType[0] == '.' {
			return imgType[1:]
		}
	}
	return imgType
}
