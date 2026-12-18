package driver

import (
	"testing"

	"github.com/liangzhaoliang95/xz-go-helper/support/storage/config"
)

func TestProviderAliases(t *testing.T) {
	for alias, original := range map[string]string{ProviderOss: ProviderAli, ProviderObs: ProviderEcloudObs} {
		a := StorageHelper{storageConfig: &config.StorageConfig{Provider: alias}}
		b := StorageHelper{storageConfig: &config.StorageConfig{Provider: original}}
		url := "https://bucket.oss-cn-test-internal.aliyuncs.com/a.jpg"
		if a.ReplaceEndPointInternal(url) != b.ReplaceEndPointInternal(url) || a.ProcessResizeImage(url) != b.ProcessResizeImage(url) {
			t.Errorf("provider %s differs from %s", alias, original)
		}
	}
}
