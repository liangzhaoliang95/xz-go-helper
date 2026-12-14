/**
 * @author  zhaoliang.liang
 * @date  2026/6/23 12:59
 */

package captcha_check_tool

type TencentCaptchaConfig struct {
	SecretId         string
	SecretKey        string
	CaptureAppId     uint64
	CaptureSecretKey string
}
