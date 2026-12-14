package tracer

import (
	"go.opentelemetry.io/otel"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
)

// 设置全局追踪器
func setTracerProvider() error {
	tp := tracesdk.NewTracerProvider(
		tracesdk.WithBatcher(&noopSyncer{}),
	)
	otel.SetTracerProvider(tp)
	return nil
}

func Init() {
	err := setTracerProvider()
	if err != nil {
		panic(err)
	}
}
