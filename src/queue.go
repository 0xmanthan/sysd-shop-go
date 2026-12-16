// RabbitMQ, ready to use (incident 05). It connects the first time you call channel().
// The queues already exist: "welcome" for welcome emails, and "welcome.dead" where rejected messages end up.
//
//	ch, err := channel()
//	ch.PublishWithContext(ctx, "", "welcome", false, false,
//		amqp.Publishing{DeliveryMode: amqp.Persistent, Body: jsonBytes})  -> publish
//	ch.Qos(10, 0, false)                    -> deliver at most 10 unacked messages to this worker at a time
//	msgs, err := ch.Consume("welcome", "", false, false, false, false, nil)
//	for m := range msgs {                   -> each message (m.Body is the JSON you published)
//		m.Ack(false)                        -> done: the queue forgets it
//		m.Nack(false, true)                 -> put it back on the queue (it comes again)
//		m.Nack(false, false)                -> give up: it moves to "welcome.dead"
//	}
//
// A message that was delivered but never acked (the worker died) is delivered again.
package main

import (
	"os"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

var (
	queueMu sync.Mutex
	queueCh *amqp.Channel
)

func channel() (*amqp.Channel, error) {
	queueMu.Lock()
	defer queueMu.Unlock()
	if queueCh != nil && !queueCh.IsClosed() {
		return queueCh, nil
	}
	url := os.Getenv("AMQP_URL")
	if url == "" {
		url = "amqp://shop:shop@rabbitmq:5672"
	}
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	if _, err := ch.QueueDeclare("welcome.dead", true, false, false, false, nil); err != nil {
		return nil, err
	}
	if _, err := ch.QueueDeclare("welcome", true, false, false, false, amqp.Table{
		"x-dead-letter-exchange": "", "x-dead-letter-routing-key": "welcome.dead",
	}); err != nil {
		return nil, err
	}
	queueCh = ch
	return ch, nil
}
