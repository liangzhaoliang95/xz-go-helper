/**
 * @author  zhaoliang.liang
 * @date  2024/12/9 17:41
 */

package k8s_tool

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DeletePod 删除一个pod
func (_this *K8sWrapClient) DeletePod(params *DeleteK8sJobParams) error {
	// 删除 pod
	deletePolicy := metav1.DeletePropagationForeground
	pods, err := _this.k8sClient.CoreV1().
		Pods(params.Ns).
		List(context.TODO(), metav1.ListOptions{
			LabelSelector: "job-name=" + params.JobName,
		})
	if err != nil {
		return err
	}
	for _, pod := range pods.Items {
		err = _this.k8sClient.CoreV1().
			Pods(params.Ns).
			Delete(context.Background(), pod.Name, metav1.DeleteOptions{
				PropagationPolicy: &deletePolicy,
			})
		if err != nil {
			return err
		}
	}
	return nil
}

// GetPodStatusByJob 根据Job获取Pod的具体状态
// 返回Pod的Phase: Pending, Running, Succeeded, Failed, Unknown
func (_this *K8sWrapClient) GetPodStatusByJob(params *GetK8sJobInfoParams) (corev1.PodPhase, error) {
	pods, err := _this.k8sClient.CoreV1().
		Pods(params.Ns).
		List(context.TODO(), metav1.ListOptions{
			LabelSelector: "job-name=" + params.JobName,
		})
	if err != nil {
		return "", err
	}

	if len(pods.Items) == 0 {
		return "", nil // 无Pod
	}

	// 返回第一个Pod的状态
	return pods.Items[0].Status.Phase, nil
}
