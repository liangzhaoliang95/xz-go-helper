/**
 * @author  zhaoliang.liang
 * @date  2026/6/21 15:14
 */

package util

import "time"

// SpinWaitWithExponentialBackoff 是一个通用的自旋等待方法，带有指数退避机制。
// 它会在指定的最大等待时间内，反复检查给定的条件函数是否为真。
// 如果条件函数在超时之前返回真，则方法返回 true；如果超时，则返回 false。
// 每次条件检查失败后，等待的间隔时间会按指定的倍数增加。
//
// 参数:
// - condition: 一个函数类型的参数，用于检查某个条件是否满足。返回 true 表示条件满足。
// - interval: 初始的等待间隔时间。
// - maxWaitTime: 最大的等待时间。如果超过这个时间，方法将返回 false。
// - backoffMultiplier: 每次条件检查失败后，等待间隔时间的倍数。用于控制指数退避的增长速度。
func SpinWaitWithExponentialBackoff(
	condition func() bool,
	interval, maxWaitTime time.Duration,
	backoffMultiplier float64,
) bool {
	timeout := time.After(maxWaitTime)

	for {
		select {
		case <-timeout:
			return false
		default:
			if condition() {
				return true
			}
			time.Sleep(interval)
			interval = time.Duration(float64(interval) * backoffMultiplier) // 使用调用方提供的倍数
		}
	}
}
