package rabbitmq

import (
	"testing"
	"time"

	"github.com/streadway/amqp"
)

func TestConsumerStopsOnClosedDeliveryChannel(t *testing.T) {
	c := consumer{chanWarp: chanWarp{g: &AMQPGroup{cls: make(chan struct{})}}}
	defer close(c.g.cls)
	deliveries := make(chan amqp.Delivery)
	close(deliveries)
	done := make(chan bool, 1)
	go func() { done <- c.consume(deliveries) }()
	select {
	case retry := <-done:
		if retry {
			t.Fatal("closed deliveries must not restart consumer on same channel")
		}
	case <-time.After(time.Second):
		t.Fatal("consumer did not exit")
	}
}
