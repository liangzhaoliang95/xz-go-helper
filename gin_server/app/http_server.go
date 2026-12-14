/**
 * @author  zhaoliang.liang
 * @date  2026/1/7 18:03
 */

package app

import (
	"time"

	"github.com/go-kratos/kratos/v2/transport/http"
)

func InitHttpServer(address string) *http.Server {
	httpSrv := http.NewServer(http.Address(address), http.Timeout(time.Second*60))
	// 设置各种服务器参数以优化性能和安全性
	httpSrv.Server.ReadTimeout = time.Second * 10  // 读取请求头的超时，设置较短避免慢客户端占用连接
	httpSrv.Server.WriteTimeout = time.Second * 90 // 写入响应的超时，应大于请求处理超时，支持长响应
	httpSrv.Server.IdleTimeout = time.Second * 120 // 空闲连接超时，设置较长以支持 HTTP keep-alive，提高并发复用
	httpSrv.Server.MaxHeaderBytes = 1 << 20        // 最大请求头大小 1MB
	return httpSrv
}
