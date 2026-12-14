/**
 * @author  zhaoliang.liang
 * @date  2026/7/20 17:52
 */

package email_tool

type EmailConfig struct {
	UserName string `json:"userName"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
}
