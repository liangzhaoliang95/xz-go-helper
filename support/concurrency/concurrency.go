package concurrency

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

// ConcurrencyLimiter 使用 Redis 的 Sorted Set 来管理任务，提供了添加、移除、获取活跃任务数和超时任务的功能，为并发控制提供了基础设施
type ConcurrencyLimiter struct {
	redisClient       *redis.Client
	redisTaskQueueKey string
}

func NewConcurrencyLimiter(
	redisClient *redis.Client,
	redisTaskQueueKey string,
) *ConcurrencyLimiter {
	return &ConcurrencyLimiter{
		redisClient:       redisClient,
		redisTaskQueueKey: redisTaskQueueKey,
	}
}

// GetActiveTaskCount 获取当前活跃任务数
func (cl *ConcurrencyLimiter) GetActiveTaskCount(ctx context.Context) (int64, error) {
	return cl.redisClient.ZCard(ctx, cl.redisTaskQueueKey).Result()
}

// GetTimeoutTasks 获取已超时的任务ID列表
func (cl *ConcurrencyLimiter) GetTimeoutTasks(
	ctx context.Context,
	taskTimeout time.Duration,
) ([]string, error) {
	now := time.Now().Unix()
	timeoutThreshold := now - int64(taskTimeout.Seconds())

	return cl.redisClient.ZRangeByScore(ctx, cl.redisTaskQueueKey, &redis.ZRangeBy{
		Min: "-inf",
		Max: strconv.FormatInt(timeoutThreshold, 10),
	}).Result()
}

// AddTask 添加新任务
func (cl *ConcurrencyLimiter) AddTask(
	ctx context.Context,
	maxConcurrency int64,
	taskID string,
) error {
	// 开始一个事务
	txf := func(tx *redis.Tx) error {
		// 获取当前活跃任务数
		count, err := tx.ZCard(ctx, cl.redisTaskQueueKey).Result()
		if err != nil {
			return err
		}

		// 检查是否超过并发限制
		if count >= maxConcurrency {
			return fmt.Errorf("当前 %s 任务数量已经达到限制数 %d", cl.redisTaskQueueKey, maxConcurrency)
		}

		// 执行事务
		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			return pipe.ZAdd(ctx, cl.redisTaskQueueKey, &redis.Z{
				Score:  float64(time.Now().Unix()),
				Member: taskID,
			}).Err()
		})
		return err
	}

	// 使用 WATCH 命令监视键，然后执行事务
	return cl.redisClient.Watch(ctx, txf, cl.redisTaskQueueKey)
}

// RemoveTask 移除任务
func (cl *ConcurrencyLimiter) RemoveTask(ctx context.Context, taskID string) error {
	return cl.redisClient.ZRem(ctx, cl.redisTaskQueueKey, taskID).Err()
}

// RemoveTasks 批量移除任务
func (cl *ConcurrencyLimiter) RemoveTasks(ctx context.Context, taskIDs []string) error {
	return cl.redisClient.ZRem(ctx, cl.redisTaskQueueKey, taskIDs).Err()
}
