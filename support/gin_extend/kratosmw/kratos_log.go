package kratosmw

import (
	"encoding/json"
	"fmt"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	klog "github.com/go-kratos/kratos/v2/log"
)

type KratosLog struct {
	logger *logger.Logger
}

func (l *KratosLog) SetLogger(logger *logger.Logger) {
	l.logger = logger
}

func (l *KratosLog) Log(level klog.Level, keyvals ...any) error {
	if len(keyvals) == 0 || len(keyvals)%2 != 0 {
		l.logger.Info(fmt.Sprint("Keyvalues must appear in pairs: ", keyvals))
		return nil
	}
	var data = make(map[string]any)
	for i := 0; i < len(keyvals); i += 2 {
		data[keyvals[i].(string)] = keyvals[i+1]
	}
	// 将data json格式化
	dataStr, err := json.Marshal(data)
	if err != nil {
		return err
	}
	traceId := "空traceId"
	operationPath := "operationPath"
	if data["trace.id"] != nil {
		traceId = data["trace.id"].(string)
	}
	if data["operation"] != nil {
		operationPath = data["operation"].(string)
	}
	l.logger.Info("[TID:" + traceId + "] [GRPC](" + operationPath + ")" + string(dataStr))
	return nil
}
