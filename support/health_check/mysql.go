package health_check

import (
	"context"
	"time"
)

const mysqlCheckDeadline = 15 * time.Second

type iPing interface {
	PingContext(ctx context.Context) error
}

func CheckMysqlActive(db iPing) error {
	ctx, cancel := context.WithTimeout(context.Background(), mysqlCheckDeadline)
	defer cancel()
	return db.PingContext(ctx)
}
