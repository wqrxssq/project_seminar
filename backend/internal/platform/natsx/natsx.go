// Package natsx connects a service to JetStream and hides the nats.go
// client from domain adapters. Domain handlers never publish: the outbox
// publisher is the only writer to the stream.
package natsx

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	// StreamEvents holds domain facts after the outbox publisher commits them.
	StreamEvents = "EVENTS"
	// StreamDLQ holds messages that exhausted MaxDeliver.
	StreamDLQ = "EVENTS_DLQ"
	// SubjectPrefix is the first token of every event subject.
	SubjectPrefix = "events."
	maxDeliver    = 5
	ackWait       = 30 * time.Second
	dupWindow     = 2 * time.Minute
	connectWait   = 20 * time.Second
)

// Conn is a JetStream connection owned by one process.
type Conn struct {
	nc *nats.Conn
	js jetstream.JetStream
}

// Message is one JetStream delivery. Ack and Nak stay inside Consume.
type Message struct {
	Subject      string
	Data         []byte
	ID           string
	NumDelivered uint64
}

// Handler processes one delivery. A non-nil error naks the message.
type Handler func(ctx context.Context, msg Message) error

// Subject is the JetStream subject for an event type such as content.deck.ready.
func Subject(eventType string) string {
	return SubjectPrefix + eventType
}

// Connect dials url (comma-separated servers are allowed) and opens JetStream.
func Connect(ctx context.Context, url, name string) (*Conn, error) {
	deadline, cancel := context.WithTimeout(ctx, connectWait)
	defer cancel()

	var last error
	for {
		nc, err := nats.Connect(url,
			nats.Name(name),
			nats.MaxReconnects(-1),
			nats.Timeout(3*time.Second),
		)
		if err == nil {
			js, jsErr := jetstream.New(nc)
			if jsErr == nil {
				return &Conn{nc: nc, js: js}, nil
			}
			nc.Close()
			last = jsErr
		} else {
			last = err
		}
		select {
		case <-deadline.Done():
			return nil, fmt.Errorf("connect nats: %w", last)
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// OpenKeyValue creates or updates a JetStream KV bucket.
func (c *Conn) OpenKeyValue(ctx context.Context, cfg jetstream.KeyValueConfig) (jetstream.KeyValue, error) {
	kv, err := c.js.CreateOrUpdateKeyValue(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open kv %s: %w", cfg.Bucket, err)
	}
	return kv, nil
}

// Close drains the connection.
func (c *Conn) Close() {
	if c == nil || c.nc == nil {
		return
	}
	c.nc.Close()
}

// EnsureStreams creates the events and DLQ streams if they are missing.
func (c *Conn) EnsureStreams(ctx context.Context, replicas int) error {
	if replicas < 1 {
		replicas = 1
	}
	_, err := c.js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:       StreamEvents,
		Subjects:   []string{SubjectPrefix + ">"},
		Storage:    jetstream.FileStorage,
		Replicas:   replicas,
		Duplicates: dupWindow,
	})
	if err != nil {
		return fmt.Errorf("ensure stream %s: %w", StreamEvents, err)
	}
	_, err = c.js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     StreamDLQ,
		Subjects: []string{"dlq.>"},
		Storage:  jetstream.FileStorage,
		Replicas: replicas,
	})
	if err != nil {
		return fmt.Errorf("ensure stream %s: %w", StreamDLQ, err)
	}
	return nil
}

// Publish writes payload to subject. msgID is the JetStream dedup key.
func (c *Conn) Publish(ctx context.Context, subject string, payload []byte, msgID string) error {
	_, err := c.js.Publish(ctx, subject, payload, jetstream.WithMsgID(msgID))
	if err != nil {
		return fmt.Errorf("publish %s: %w", subject, err)
	}
	return nil
}

// Consume starts a durable pull consumer. The returned stop function ends it.
func (c *Conn) Consume(ctx context.Context, durable, filter string, h Handler) (func(), error) {
	cons, err := c.js.CreateOrUpdateConsumer(ctx, StreamEvents, jetstream.ConsumerConfig{
		Durable:       durable,
		FilterSubject: filter,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       ackWait,
		MaxDeliver:    maxDeliver,
	})
	if err != nil {
		return nil, fmt.Errorf("consumer %s: %w", durable, err)
	}

	cc, err := cons.Consume(func(msg jetstream.Msg) {
		c.handle(ctx, msg, h)
	})
	if err != nil {
		return nil, fmt.Errorf("consume %s: %w", durable, err)
	}
	return cc.Stop, nil
}

func (c *Conn) handle(ctx context.Context, msg jetstream.Msg, h Handler) {
	meta, err := msg.Metadata()
	delivered := uint64(1)
	if err == nil && meta != nil {
		delivered = meta.NumDelivered
	}
	in := Message{
		Subject:      msg.Subject(),
		Data:         msg.Data(),
		ID:           msg.Headers().Get(nats.MsgIdHdr),
		NumDelivered: delivered,
	}
	if err := h(ctx, in); err != nil {
		if delivered >= maxDeliver {
			_ = c.publishDLQ(ctx, msg)
			_ = msg.Term()
			return
		}
		_ = msg.Nak()
		return
	}
	_ = msg.Ack()
}

func (c *Conn) publishDLQ(ctx context.Context, msg jetstream.Msg) error {
	subject := "dlq." + strings.TrimPrefix(msg.Subject(), SubjectPrefix)
	_, err := c.js.Publish(ctx, subject, msg.Data(), jetstream.WithMsgID("dlq-"+msg.Headers().Get(nats.MsgIdHdr)))
	if err != nil {
		return fmt.Errorf("publish dlq: %w", err)
	}
	return nil
}
