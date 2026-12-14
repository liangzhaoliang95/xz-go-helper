package support

import (
	"github.com/liangzhaoliang95/xz-go-helper/support/json_util"
	"os"
	"strings"
)

type VersionInfo struct {
	Version string `json:"version"`
}

func GetVersion() string {
	var config = &VersionInfo{}
	content, err := os.ReadFile("./version.json")
	if err != nil {
		return "1.0.0"
	}
	err = json_util.JsonUnmarshal(content, config)
	if err != nil {
		return "1.0.0"
	}
	return config.Version
}

func IsDev() bool {
	return strings.Contains(os.Getenv("PLASO_ENV"), "dev")
}

func IsTest() bool {
	return strings.Contains(os.Getenv("PLASO_ENV"), "test")
}

func IsLocal() bool {
	return strings.Contains(os.Getenv("PLASO_ENV"), "local")
}

func IsProd() bool {
	return !IsDev() && !IsTest() && !IsLocal()
}

func IsGray() bool {
	return strings.Contains(os.Getenv("PLASO_ENV"), "gray")
}

func GetShortEnv() string {
	envStr := strings.ToLower(os.Getenv("PLASO_ENV"))
	if envStr == "" {
		return "x"
	}
	return envStr[0:1]
}
