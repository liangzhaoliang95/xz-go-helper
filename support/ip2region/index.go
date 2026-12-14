/**
 * @author  zhaoliang.liang
 * @date  2026/6/18 15:14
 */

package ip2region

import (
	"context"
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"github.com/liangzhaoliang95/xz-go-helper/support/util"
	"github.com/liangzhaoliang95/xz-go-helper/support/util/http_util"

	"github.com/gin-gonic/gin"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
)

var Ip2RegionUtilInstance *Ip2RegionUtil

const Ip2regionPath = "https://cdn-plaso-school.plaso.cn/cdn/rongke/ip2region/ip2region.xdb"

func InitRegion() {
	// oss下载
	localPath := "./ip2region/ip2region.xdb"
	err := util.PreCheckDir(localPath)
	if err != nil {
		logger.Error("ip2region dir check failed", err)
	}
	err = http_util.Down(
		Ip2regionPath,
		localPath,
	)
	if err != nil {
		logger.Error("ip2region download failed", err)
	}
	Ip2RegionUtilInstance, _ = NewIp2RegionUtil(localPath)
	if Ip2RegionUtilInstance == nil {
		logger.Error("ip2region init failed")
	}
}

func GetIp2RegionUtilInstance() *Ip2RegionUtil {
	if Ip2RegionUtilInstance == nil {
		InitRegion()
	}
	return Ip2RegionUtilInstance
}

// GenIpAddress 生成IP地址的地理位置信息
// 参数:
//   - c: Gin上下文
//   - ip: IP地址
//
// 返回:
//   - string: 地理位置信息，格式为"省份/城市"
//
// 功能: 根据IP地址查询对应的省份和城市信息

func GetTraceId(ctx context.Context) string {
	traceId := ctx.Value("traceId")
	if traceId != nil {
		return fmt.Sprintf("%s", traceId)
	}
	if traceId = tracing.TraceID()(ctx); traceId != "" {
		return fmt.Sprintf("%s", traceId)
	}
	return ""
}

func GenIpAddress(c *gin.Context, ip string) string {
	log := logger.LogPrefix(GetTraceId(c.Request.Context()))
	log.Info("genIpaddr for ip %s for release", ip)
	ip2regionClient := GetIp2RegionUtilInstance()
	if ip2regionClient == nil {
		log.Error("ip2region client is nil")
		return "未知"
	}
	region, err := ip2regionClient.GetRegionStrWithSeparator(
		ip,
		[]RegionType{RegionTypeProvince, RegionTypeCity},
		"/",
	)
	log.Info("genIpaddr for ip %s for release %s", ip, region)
	if err != nil || len(region) == 0 {
		log.Info("genIpaddr for ip %s for new %s", ip, region)
		region, _ = ip2regionClient.GetRegionStrWithSeparator(
			ip,
			[]RegionType{
				RegionTypeProvince,
				RegionTypeCity,
			},
			"/",
		)
		log.Info("genIpaddr for ip %s for new %s", ip, region)
	}
	log.Info("genIpaddr for ip %s result %s", ip, region)
	return region
}
