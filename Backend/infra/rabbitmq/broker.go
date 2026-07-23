package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"todo-agent/application"
)

const deadLetterExchange = "agent.dlx"

type Broker struct {
	conn      *amqp.Connection
	channel   *amqp.Channel
	queue     string
	publishMu sync.Mutex
}

func Open(url, queue string) (*Broker, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("dial rabbitmq: %w", err)
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	b := &Broker{conn: conn, channel: ch, queue: queue}
	if err = b.declare(); err != nil {
		_ = b.Close()
		return nil, err
	}
	return b, nil
}

func (b *Broker) declare() error {
	if err := b.channel.ExchangeDeclare(deadLetterExchange, "direct", true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := b.channel.QueueDeclare(b.queue+".dead", true, false, false, false, nil); err != nil {
		return err
	}
	if err := b.channel.QueueBind(b.queue+".dead", b.queue, deadLetterExchange, false, nil); err != nil {
		return err
	}
	_, err := b.channel.QueueDeclare(b.queue, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange":    deadLetterExchange,
		"x-dead-letter-routing-key": b.queue,
	})
	return err
}

func (b *Broker) Publish(ctx context.Context, message application.Message) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	return b.publish(ctx, body, 0)
}

func (b *Broker) publish(ctx context.Context, body []byte, retry int32) error {
	b.publishMu.Lock()
	defer b.publishMu.Unlock()
	return b.channel.PublishWithContext(ctx, "", b.queue, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		Timestamp:    time.Now().UTC(),
		Headers:      amqp.Table{"x-retry": retry},
		Body:         body,
	})
}

func (b *Broker) Consume(ctx context.Context, handler func(context.Context, application.Message) error, failed func(context.Context, application.Message, error) error) error {
	if err := b.channel.Qos(1, 0, false); err != nil {
		return err
	}
	deliveries, err := b.channel.Consume(b.queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case delivery, ok := <-deliveries:
			if !ok {
				return fmt.Errorf("rabbitmq delivery channel closed")
			}
			var message application.Message
			if err := json.Unmarshal(delivery.Body, &message); err != nil {
				_ = delivery.Nack(false, false)
				continue
			}
			if err := handler(ctx, message); err != nil {
				retry, _ := delivery.Headers["x-retry"].(int32)
				log.Printf("task %s action %s failed: %v", message.TaskID, message.Action, err)
				if retry < 3 && b.publish(ctx, delivery.Body, retry+1) == nil {
					_ = delivery.Ack(false)
				} else {
					if failedErr := failed(ctx, message, err); failedErr != nil {
						log.Printf("mark task %s failed: %v", message.TaskID, failedErr)
					}
					_ = delivery.Nack(false, false)
				}
				continue
			}
			_ = delivery.Ack(false)
		}
	}
}

func (b *Broker) Close() error { _ = b.channel.Close(); return b.conn.Close() }
