/**
 * @author  zhaoliang.liang
 * @date  2026/6/21 16:49
 */

package tencent

type TencentNls struct {
	SecretId  string `json:"secretId"`
	SecretKey string `json:"secretKey"`
}

const (
	NULL_TEXT               = "null"
	AudioTransSuccessStatus = 2 // 语音转文字成功状态  0 任务等待中 1 执行中 2 任务成功 3 任务失败
)
