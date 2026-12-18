package ip2region

import (
	"errors"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"
	"strings"
	"time"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

// RegionLayout 指定 XDB 数据列的顺序。
type RegionLayout int

const (
	LayoutLegacy      RegionLayout = iota // 国家|区域|省|市|运营商
	LayoutWithISOCode                     // 国家|省|市|运营商|国家代码
)

type Ip2RegionUtil struct {
	layout  RegionLayout
	version *xdb.Version
	cBuff   []byte
}

type Region struct {
	Country  string
	Province string
	City     string
	ISP      string
}

type RegionType int

// 中国|0|江苏省|南京市|电信
const (
	RegionTypeCountry  RegionType = 0 // 国家
	RegionTypeProvince RegionType = 2 // 省
	RegionTypeCity     RegionType = 3 // 市
	RegionTypeISP      RegionType = 4 // 运营商
)

// 加载ip2region.xdb文件到内存(10M左右)
func NewIp2RegionUtil(dbPath string) (*Ip2RegionUtil, error) {
	return NewIp2RegionUtilWithLayout(dbPath, LayoutLegacy)
}

// NewIp2RegionUtilWithLayout 使用指定的列顺序加载 XDB，避免根据字段值猜测格式。
func NewIp2RegionUtilWithLayout(dbPath string, layout RegionLayout) (*Ip2RegionUtil, error) {
	if layout != LayoutLegacy && layout != LayoutWithISOCode {
		return nil, errors.New("unsupported XDB layout")
	}
	util := &Ip2RegionUtil{layout: layout}
	var err error
	util.cBuff, err = xdb.LoadContentFromFile(dbPath)
	if err != nil {
		logger.Error("failed to load content from `%s`: %s\n", dbPath, err)
		return nil, err
	}

	header, err := xdb.LoadHeaderFromBuff(util.cBuff)
	if err != nil {
		logger.Error("failed to load header from `%s`: %s\n", dbPath, err)
		return nil, err
	}
	util.version, err = xdb.VersionFromHeader(header)
	if err != nil {
		logger.Error("failed to detect IP version from `%s`: %s\n", dbPath, err)
		return nil, err
	}

	return util, nil
}

// 根据ip获取地区,返回结构体
func (i *Ip2RegionUtil) GetRegion(ip string) (*Region, error) {
	regionArr, err := i.getRegionSlice(ip)
	if err != nil {
		return nil, err
	}

	if regionArr == nil {
		return nil, errors.New("regionArr is nil")
	}
	region := &Region{
		Country:  regionArr[RegionTypeCountry],
		Province: regionArr[RegionTypeProvince],
		City:     regionArr[RegionTypeCity],
		ISP:      regionArr[RegionTypeISP],
	}

	return region, nil
}

// 根据ip获取指定级别的地区信息,返回拼接好的字符串
func (i *Ip2RegionUtil) GetRegionStrWithSeparator(
	ip string,
	regionType []RegionType,
	separator string,
) (string, error) {
	region, err := i.getRegionSlice(ip)
	if err != nil {
		return "", err
	}

	regionStr := ""
	if region != nil {
		for _, v := range regionType {
			regionStr += region[v] + separator
		}
	}
	// 去除可能多出来的/
	regionStr = strings.Trim(regionStr, "/")

	return regionStr, nil
}

func (i *Ip2RegionUtil) getRegionSlice(ip string) ([]string, error) {
	searcher, err := xdb.NewWithBuffer(i.version, i.cBuff)
	if err != nil {
		logger.Error("failed to create searcher: %s\n", err.Error())
		return nil, err
	}

	defer searcher.Close()

	var tStart = time.Now()
	regionStr, err := searcher.Search(ip)
	if err != nil {
		logger.Error("failed to SearchIP(%s): %s\n", ip, err)
		return nil, err
	}

	logger.Info("region: %s, took: %s\n", regionStr, time.Since(tStart))

	return parseRegion(regionStr, i.layout)
}

func parseRegion(regionStr string, layout RegionLayout) ([]string, error) {
	// 中国|0|江苏省|南京市|电信
	splitRegion := strings.Split(regionStr, "|")

	if len(splitRegion) != 5 {
		return nil, errors.New("regionStr split error")
	}
	if layout == LayoutWithISOCode {
		splitRegion = []string{splitRegion[0], "", splitRegion[1], splitRegion[2], splitRegion[3]}
	}
	for j := range splitRegion {
		if splitRegion[j] == "0" {
			splitRegion[j] = ""
		}
	}
	return splitRegion, nil
}
