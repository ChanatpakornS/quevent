package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"quevent/internal/adapter/handler"
	"quevent/internal/adapter/rabbitmq"
	"quevent/internal/common/logger"
	"quevent/internal/config"
	"quevent/internal/core/service"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.Log.Level)

	rmqConn := rabbitmq.NewConnection(cfg.RabbitMQ)
	if err := rmqConn.Connect(); err != nil {
		logger.Error("rabbitmq connection failed", "error", err)
		os.Exit(1)
	}
	defer rmqConn.Close()

	ch, err := rmqConn.Channel()
	if err != nil {
		logger.Error("rabbitmq channel failed", "error", err)
		os.Exit(1)
	}
	if err := rmqConn.DeclareTopology(ch); err != nil {
		logger.Error("rabbitmq topology failed", "error", err)
		os.Exit(1)
	}
	ch.Close()

	publisher, err := rabbitmq.NewPublisher(rmqConn, cfg.RabbitMQ.Exchange)
	if err != nil {
		logger.Error("publisher init failed", "error", err)
		os.Exit(1)
	}
	defer publisher.Close()

	consumer, err := rabbitmq.NewConsumer(rmqConn, cfg.RabbitMQ.QueueName)
	if err != nil {
		logger.Error("consumer init failed", "error", err)
		os.Exit(1)
	}
	defer consumer.Close()

	broker := handler.NewBroker()
	broker.Start()
	defer broker.Stop()

	queueService := service.NewQueueService(publisher, consumer, broker)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := queueService.StartConsumer(ctx); err != nil {
		logger.Error("consumer start failed", "error", err)
		os.Exit(1)
	}

	app := fiber.New(fiber.Config{
		AppName: "quevent",
	})

	app.Use(cors.New(cors.Config{
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
	}))

	healthHandler := handler.NewHealthHandler()
	queueHandler := handler.NewQueueHandler(queueService)
	sseHandler := handler.NewSSEHandler(queueService)

	healthHandler.Register(app)
	queueHandler.Register(app)
	sseHandler.Register(app)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.Server.Port)
		logger.Info("server starting", "port", cfg.Server.Port)
		if err := app.Listen(addr); err != nil {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	logger.Info("shutting down", "signal", sig.String())
	cancel()

	queueService.Stop()

	if err := app.Shutdown(); err != nil {
		logger.Error("server shutdown failed", "error", err)
	}

	logger.Info("server stopped")
}
