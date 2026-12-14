/**
 * @author  zhaoliang.liang
 * @date  2026/7/8 20:03
 */

package tracer

import (
	"context"

	tracesdk "go.opentelemetry.io/otel/sdk/trace"
)

type noopSyncer struct{}

func (noop *noopSyncer) ExportSpans(ctx context.Context, spans []tracesdk.ReadOnlySpan) error {
	// 自定义的批处理逻辑，不执行任何操作，直接返回 nil
	return nil
}

func (noop *noopSyncer) Shutdown(ctx context.Context) error {
	// 无需关闭,直接返回 nil
	return nil
}
