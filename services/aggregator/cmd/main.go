package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"developer-metrics-pipeline/aggregator/internal/config"
	"developer-metrics-pipeline/aggregator/internal/domain"
	"developer-metrics-pipeline/aggregator/internal/infra/api"
	"developer-metrics-pipeline/aggregator/internal/infra/queue"
	"developer-metrics-pipeline/aggregator/internal/infra/repository"
	"developer-metrics-pipeline/aggregator/internal/usecase"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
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

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	awsCfg, err := awsconfig.LoadDefaultConfig(rootCtx,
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
	dynamoClient := dynamodb.NewFromConfig(awsCfg)

	processedQueue := queue.NewSQSQueue(sqsClient, cfg.ProcessedQueueURL)
	repo := repository.NewDynamoRepository(dynamoClient, cfg.EventsTable, cfg.SummaryTable)
	aggregateEvent := usecase.NewAggregateEventUseCase(repo, cfg.RetryAttempts, cfg.RetryBase)

	server := api.NewServer(repo, processedQueue)
	httpServer := &http.Server{Addr: cfg.HTTPAddr, Handler: server.Handler()}

	go func() {
		logger.Info("api iniciada", slog.String("addr", cfg.HTTPAddr))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("api falhou", slog.String("erro", err.Error()))
			stop()
		}
	}()

	jobs := make(chan types.Message, cfg.Workers*2)
	var wg sync.WaitGroup

	for i := 1; i <= cfg.Workers; i++ {
		workerID := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			for msg := range jobs {
				handleMessage(rootCtx, logger, processedQueue, aggregateEvent, workerID, msg)
			}
		}()
	}

	logger.Info("aggregator iniciado", slog.Int("workers", cfg.Workers))
	pollLoop(rootCtx, logger, processedQueue, jobs, cfg)
	close(jobs)
	wg.Wait()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)

	logger.Info("aggregator finalizado")
}

func pollLoop(ctx context.Context, logger *slog.Logger, processedQueue queue.SQSQueue, jobs chan<- types.Message, cfg config.Config) {
	for ctx.Err() == nil {
		messages, err := processedQueue.Receive(ctx, int32(cfg.MaxMessages), cfg.PollWaitSeconds, cfg.VisibilityTimeoutSeconds)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Error("falha ao receber mensagens processadas", slog.String("erro", err.Error()))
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

func handleMessage(ctx context.Context, logger *slog.Logger, processedQueue queue.SQSQueue, aggregateEvent usecase.AggregateEventUseCase, workerID int, msg types.Message) {
	body := aws.ToString(msg.Body)
	eventID := domain.ExtractEventID([]byte(body))
	log := logger.With(slog.String("event_id", eventID), slog.Int("worker_id", workerID))

	result, err := aggregateEvent.Handle(ctx, []byte(body))
	if err != nil {
		log.Warn("processed event rejeitado ou falhou; mensagem permanecerá na fila para retry/dlq", slog.String("erro", err.Error()))
		return
	}

	deleteCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := processedQueue.Delete(deleteCtx, aws.ToString(msg.ReceiptHandle)); err != nil {
		log.Error("falha ao excluir mensagem processada", slog.String("erro", err.Error()))
		return
	}

	if result.Duplicate {
		log.Info("evento processado é duplicado, ignorando agregação", slog.String("event_id", result.EventID))
		return
	}
	log.Info("processed event agregado", slog.String("event_id", result.EventID))
}
