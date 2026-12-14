/**
 * @author  zhaoliang.liang
 * @date  2026/6/24 12:01
 */

package aliyun_quota

type AliQuotaConfig struct {
	AccessKeyId        string  `json:"accessKeyId"`
	AccessKeySecret    string  `json:"accessKeySecret"`
	EipQuotaActionCode string  `json:"eipQuotaActionCode"` // 查询EIP配额的actionCode
	EipDowngradeLevel  float32 `json:"eipDowngradeLevel"`  // EIP降级比列 0.8
}
