/**
 * @author  zhaoliang.liang
 * @date  2024/7/12 0012 15:49
 */

package k8s_tool

import (
	"os"
	"sync"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

type K8sWrapClient struct {
	k8sClient *kubernetes.Clientset
	Schedule  string
}

var k8sClientInstanceMap sync.Map

func setK8sClient(key string, client *K8sWrapClient) {
	k8sClientInstanceMap.Store(key, client)
}

func getK8sClient(key string) *K8sWrapClient {
	client, exist := k8sClientInstanceMap.Load(key)
	if !exist {
		return nil
	}
	return client.(*K8sWrapClient)
}

func InitK8sWrapClientFromFile(region string, kubeConfigPath string, schedule string) {
	if kubeConfigPath == "" {
		panic("kubeconfig path is empty " + region)
	}
	// 判断文件是否存在
	if _, err := os.Stat(kubeConfigPath); err != nil {
		panic("kubeconfig file not exist " + region)
	}

	// 加载 kubeconfig 文件并创建一个 Kubernetes 客户端配置
	kubeconfig, err := clientcmd.BuildConfigFromFlags("", kubeConfigPath)
	if err != nil {
		panic(err)
	}

	// 创建 Kubernetes 客户端
	clientset, err := kubernetes.NewForConfig(kubeconfig)
	if err != nil {
		panic(err)
	}
	K8sShWrapClientInstance := &K8sWrapClient{
		k8sClient: clientset,
		Schedule:  schedule,
	}
	setK8sClient(region, K8sShWrapClientInstance)
}

func GetK8sWrapClient(region string) *K8sWrapClient {
	return getK8sClient(region)
}

func InitK8sWrapClientByMap(kubeconfigMap []*KubeConfig) {
	for _, value := range kubeconfigMap {
		InitK8sWrapClientFromFile(value.Region, value.ConfigPath, value.Schedule)
	}
}
