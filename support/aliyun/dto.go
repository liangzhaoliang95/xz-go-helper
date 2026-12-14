/**
 * @author  zhaoliang.liang
 * @date  2026/6/21 16:45
 */

package aliyun

type AliLiveConfig struct {
	AppName         string `json:"appName"`         // 应用名
	PushDomain      string `json:"pushDomain"`      // 推流域名
	PushSignKey     string `json:"pushSignKey"`     // 推流签名key
	CallBackKey     string `json:"callBackKey"`     // 回调鉴权key
	PullDomain      string `json:"pullDomain"`      // 拉流域名
	PullSignKey     string `json:"pullSignKey"`     // 拉流签名key
	AccessKeyId     string `json:"accessKeyId"`     // stsKey
	AccessKeySecret string `json:"accessKeySecret"` // stsSecret
}
