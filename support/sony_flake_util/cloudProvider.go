package sony_flake_util

import (
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
)

var providerEnv string

func initProvider(provider string) {
	if provider == "" {
		panic("providerEnv is empty")
	}
	providerEnv = provider
}

// GetProvider 获取注册时设置的云服务商 目前只有: ALIYUN ECLOUD
func GetProvider() string {
	return providerEnv
}

func getCloudId() int {
	switch providerEnv {
	case "ALIYUN":
		return 0
	case "ECLOUD":
		return 1
	default:
		logger.Warn("providerEnv is not support")
		return 0
	}
}
