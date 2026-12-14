/**
 * @author  zhaoliang.liang
 * @date  2026/6/22 10:04
 */

package k8s_tool

type KubeConfig struct {
	ConfigPath string `json:"configPath"` // kubeconfig路径
	Region     string `json:"region"`     // 地域
	Schedule   string `json:"schedule"`   // eci/pod
}
