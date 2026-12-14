package sony_flake_util

import (
	"time"

	"github.com/yitter/idgenerator-go/idgen"
)

/*
*
ID组成说明
本算法生成的ID由3部分组成（沿用雪花算法定义）：
+-------------------------+--------------+----------+
| 1.相对基础时间的时间差 | 2.WorkerId | 3.序列数 |
+-------------------------+--------------+----------+
第1部分，时间差，是生成ID时的系统时间减去 BaseTime 的总时间差（毫秒单位）。
第2部分，WorkerId，是区分不同机器或不同应用的唯一ID，最大值由 WorkerIdBitLength（默认6）限定。
第3部分，序列数，是每毫秒下的序列数，由参数中的 SeqBitLength（默认6）限定。
323128536399852        (当前，长度：15)
839819225612265        (运行1年，长度：15)
8595767122722789       (2040年，长度：16，可用16年未达到js number9007199254740991)
*/
func initShortSnowFlake() {
	var options = idgen.NewIdGeneratorOptions(workId)
	// options.WorkerIdBitLength = 10  // 默认值6，限定 WorkerId 最大值为2^6-1，即默认最多支持64个节点。
	// options.SeqBitLength = 6; // 默认值6，限制每毫秒生成的ID个数。若生成速度超过5万个/秒，建议加大 SeqBitLength 到 10。
	// options.BaseTime = Your_Base_Time // 如果要兼容老系统的雪花算法，此处应设置为老系统的BaseTime。
	// ...... 其它参数参考 IdGeneratorOptions 定义。

	// workId: 高两位 cloudId + 低10位分配的workId
	options.WorkerIdBitLength = 9
	options.SeqBitLength = 5
	options.BaseTime = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).UnixMilli()

	// 保存参数（务必调用，否则参数设置不生效）：
	idgen.SetIdGenerator(options)
}

func GenShortSnowflakeId() int64 {
	return idgen.NextId()
}
