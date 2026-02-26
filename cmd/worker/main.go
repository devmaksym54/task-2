package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/IBM/sarama"
	"github.com/dawitel/task-2/internal/pkg/config"
	"github.com/dawitel/task-2/internal/pkg/logger"
	"github.com/dawitel/task-2/internal/worker/outbox"
)

func main() {
	if err := run(); err != nil {
		logger.Error("worker failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cfg := config.LoadFromEnv()
	client, err := spanner.NewClient(ctx, cfg.DatabasePath())
	if err != nil {
		return err
	}
	defer client.Close()
	saramaCfg := sarama.NewConfig()
	saramaCfg.Producer.Return.Successes = true
	saramaCfg.Producer.RequiredAcks = sarama.WaitForLocal
	producer, err := sarama.NewSyncProducer(cfg.KafkaBrokers, saramaCfg)
	if err != nil {
		return err
	}
	defer producer.Close()
	pub := outbox.NewPublisher(client, producer, cfg.KafkaTopic, 100, 5*time.Second)
	logger.Info("outbox worker started", "topic", cfg.KafkaTopic)
	return pub.Run(ctx)
}
