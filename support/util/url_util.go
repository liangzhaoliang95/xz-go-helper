/**
 * @author  zhaoliang.liang
 * @date  2025/7/11 14:20
 */

package util

import (
	"fmt"
	"net/url"
	"strings"
)

func GetUrlPathByFullUrl(urlPath string) (string, error) {
	// 如果不含协议，加上默认协议（http）以方便解析
	if !strings.HasPrefix(urlPath, "http://") && !strings.HasPrefix(urlPath, "https://") {
		urlPath = "http://" + urlPath
	}

	parsedURL, err := url.Parse(urlPath)
	if err != nil {
		return "", fmt.Errorf("解析URL失败: %v", err)
	}

	return parsedURL.Path, nil
}
