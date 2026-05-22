package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"developer-metrics-pipeline/processor/internal/config"
	"developer-metrics-pipeline/processor/internal/domain"
	"developer-metrics-pipeline/processor/internal/infra/queue"
	"developer-metrics-pipeline/processor/internal/usecase"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("falha ao carregar config", slog.String("erro", err.Error()))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(cfg.AWSRegion),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")),
		awsconfig.WithEndpointResolverWithOptions(aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
			if cfg.AWSEndpoint != "" {
				return aws.Endpoint{URL: cfg.AWSEndpoint, HostnameImmutable: true}, nil
			}
			return aws.Endpoint{}, &aws.EndpointNotFoundError{}
		})),
	)
	if err != nil {
		logger.Error("falha ao criar configuração aws", slog.String("erro", err.Error()))
		os.Exit(1)
	}

	sqsClient := sqs.NewFromConfig(awsCfg)
	rawQueue := queue.NewSQSQueue(sqsClient, cfg.RawQueueURL)
	processedQueue := queue.NewSQSQueue(sqsClient, cfg.ProcessedQueueURL)
	processEvent := usecase.NewProcessEventUseCase(processedQueue, cfg.ProcessorID, cfg.RetryAttempts, cfg.RetryBase)

	jobs := make(chan types.Message, cfg.Workers*2)
	var wg sync.WaitGroup

	for i := 1; i <= cfg.Workers; i++ {
		workerID := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			for msg := range jobs {
				handleMessage(ctx, logger, rawQueue, processEvent, workerID, msg)
			}
		}()
	}

	logger.Info("processor iniciado", slog.Int("workers", cfg.Workers))

	pollLoop(ctx, logger, rawQueue, jobs, cfg)
	close(jobs)
	wg.Wait()

	logger.Info("processor finalizado")
}

func pollLoop(ctx context.Context, logger *slog.Logger, rawQueue queue.SQSQueue, jobs chan<- types.Message, cfg config.Config) {
	for ctx.Err() == nil {
		messages, err := rawQueue.Receive(ctx, int32(cfg.MaxMessages), cfg.PollWaitSeconds, cfg.VisibilityTimeoutSeconds)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Error("falha ao receber mensagens raw", slog.String("erro", err.Error()))
			time.Sleep(time.Second)
			continue
		}

		for _, msg := range messages {
			select {
			case jobs <- msg:
			case <-ctx.Done():
				return
			}
		}
	}
}

func handleMessage(ctx context.Context, logger *slog.Logger, rawQueue queue.SQSQueue, processEvent usecase.ProcessEventUseCase, workerID int, msg types.Message) {
	body := aws.ToString(msg.Body)
	eventID := domain.ExtractEventID([]byte(body))
	log := logger.With(slog.String("event_id", eventID), slog.Int("worker_id", workerID))

	processed, err := processEvent.Handle(ctx, []byte(body))
	if err != nil {
		log.Warn("raw event rejeitado ou falha; mensagem permanecerá na fila para retry/dlq", slog.String("erro", err.Error()))
		return
	}

	deleteCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rawQueue.Delete(deleteCtx, aws.ToString(msg.ReceiptHandle)); err != nil {
		log.Error("falha ao excluir mensagem raw", slog.String("erro", err.Error()))
		return
	}

	log.Info("raw event processado", slog.String("developer_id", processed.DeveloperID), slog.String("metric_type", processed.MetricType))
}
