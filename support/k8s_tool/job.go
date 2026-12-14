package k8s_tool

import (
	"context"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// 获取一个job的状态
func (_this *K8sWrapClient) GetJobInfo(params *GetK8sJobInfoParams) (*batchv1.JobStatus, error) {
	job, err := _this.k8sClient.BatchV1().
		Jobs(params.Ns).
		Get(context.Background(), params.JobName, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return &job.Status, nil
}

// 删除一个Job
func (_this *K8sWrapClient) DeleteJob(params *DeleteK8sJobParams) error {
	// 删除 Job
	deletePolicy := metav1.DeletePropagationForeground
	err := _this.k8sClient.BatchV1().
		Jobs(params.Ns).
		Delete(context.Background(), params.JobName, metav1.DeleteOptions{
			PropagationPolicy: &deletePolicy,
		})
	if err != nil {
		return err
	}
	return nil
}

// 创建一个Job
func (_this *K8sWrapClient) CreateJob(params *CreateK8sJobParams) error {
	// 创建 Job 对象
	// 1s就释放
	terminationGracePeriodSeconds := int64(1)
	backoffLimit := int32(0)
	annotations := map[string]string{
		"sidecar.istio.io/inject":      "false",
		"k8s.aliyun.com/eci-use-specs": params.EciUseSpecs,
		"k8s.aliyun.com/eci-auto-imc":  "true",
		// "k8s.aliyun.com/eci-spot-strategy": "SpotAsPriceGo",
	}
	if len(params.Annotations) > 0 {
		for k, v := range params.Annotations {
			annotations[k] = v
		}
	}

	jobSpec := batchv1.JobSpec{
		BackoffLimit: &backoffLimit,
		Template: corev1.PodTemplateSpec{
			ObjectMeta: metav1.ObjectMeta{
				Annotations: annotations,
			},

			Spec: corev1.PodSpec{
				RestartPolicy: corev1.RestartPolicyNever,
				Containers:    params.Containers,

				ImagePullSecrets: []corev1.LocalObjectReference{
					{
						Name: "plaso-secret",
					},
					{
						Name: "rongke-docker-secret",
					},
				},
				Volumes: []corev1.Volume{
					{
						Name: "shm",
						VolumeSource: corev1.VolumeSource{
							EmptyDir: &corev1.EmptyDirVolumeSource{
								Medium: corev1.StorageMediumMemory,
								SizeLimit: func() *resource.Quantity {
									q := resource.MustParse("1Gi")
									return &q
								}(),
							},
						},
					},
				},
				TerminationGracePeriodSeconds: &terminationGracePeriodSeconds,
			},
		},
	}

	if params.WatchDogTime != 0 {
		// 任务最长时间
		jobSpec.ActiveDeadlineSeconds = &params.WatchDogTime
	}
	if params.KillSaveTime != 0 {
		// 任务结束后pod保留时间
		jobSpec.TTLSecondsAfterFinished = &params.KillSaveTime
	}

	job := &batchv1.Job{

		ObjectMeta: metav1.ObjectMeta{

			Name:      params.JobName,
			Namespace: params.Ns,
			Annotations: map[string]string{
				"sidecar.istio.io/inject": "false",
			},
		},
		Spec: jobSpec,
	}

	// 创建 Job
	result, err := _this.k8sClient.BatchV1().
		Jobs(params.Ns).
		Create(context.TODO(), job, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	logger.Info("Job created: %q", result.GetObjectMeta().GetName())
	return nil
}
