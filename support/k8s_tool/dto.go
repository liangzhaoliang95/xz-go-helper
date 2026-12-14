/**
 * @author  zhaoliang.liang
 * @date  2023/12/11 0011 17:57
 */

package k8s_tool

import (
	"github.com/liangzhaoliang95/xz-go-helper/support/json_util"

	corev1 "k8s.io/api/core/v1"
)

type CreateK8sJobParams struct {
	JobName        string             // 任务名称
	WatchDogTime   int64              // 任务执行最大时长 单位秒 30m
	Completions    int32              // 任务完成数量
	KillSaveTime   int32              // 任务完成后的保留时间 单位秒 60S
	Containers     []corev1.Container // 容器
	Ns             string             // 命名空间
	KubeConfigPath string             // kubeconfig文件路径
	EciUseSpecs    string             // eci使用的资源
	Annotations    map[string]string  // 任务注解
}

func (k *CreateK8sJobParams) String() string {
	return json_util.Prettify(k)
}

type GetK8sJobInfoParams struct {
	JobName string // 任务名称
	Ns      string // 命名空间
}

type DeleteK8sJobParams struct {
	JobName string // 任务名称
	Ns      string // 命名空间
}

func (k *GetK8sJobInfoParams) String() string {
	return json_util.Prettify(k)
}
