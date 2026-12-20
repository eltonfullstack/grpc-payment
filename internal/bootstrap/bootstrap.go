package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"paymentgrpc/internal/config"

	grpcHandler "paymentgrpc/internal/handler/grpc"
	mongoInfra "paymentgrpc/internal/infra/mongo"
	postgresInfra "paymentgrpc/internal/infra/postgres"

	"paymentgrpc/internal/usecase"
)

const (
	initializeTimeout = 10 * time.Second
)

type Application struct {
	GRPCServer *grpc.Server
	Postgres   *pgxpool.Pool
	Mongo      interface {
		Disconnect(context.Context) error
	}
}

func New(cfg *config.Config) (*Application, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		initializeTimeout,
	)
	defer cancel()

	// PostgreSQL
	postgresDB, err := postgresInfra.Connect(
		ctx,
		cfg.PostgresDSN,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize postgres: %w", err)
	}

	// MongoDB
	mongoClient, err := mongoInfra.Connect(
		ctx,
		cfg.MongoURI,
	)
	if err != nil {
		postgresDB.Close()

		return nil, fmt.Errorf("initialize mongo: %w", err)
	}

	// Repositories
	paymentRepository, err := postgresInfra.NewPaymentRepository(
		postgresDB,
	)
	if err != nil {
		mongoClient.Disconnect(ctx)
		postgresDB.Close()

		return nil, fmt.Errorf("initialize payment repository: %w", err)
	}

	mongoDatabase := mongoClient.Database(
		cfg.MongoDBName,
	)

	historyRepository, err := mongoInfra.NewPaymentHistoryRepository(
		mongoDatabase,
	)
	if err != nil {
		mongoClient.Disconnect(ctx)
		postgresDB.Close()

		return nil, fmt.Errorf("initialize payment history repository: %w", err)
	}

	// Use Cases
	createPayment := usecase.NewCreatePaymentUseCase(
		paymentRepository,
		historyRepository,
	)

	getPayment := usecase.NewGetPaymentUseCase(
		paymentRepository,
	)

	listPayments := usecase.NewListPaymentsUseCase(
		paymentRepository,
	)

	getPaymentHistory := usecase.NewGetPaymentHistoryUseCase(
		historyRepository,
	)

	// Handler
	paymentHandler := grpcHandler.NewPaymentHandler(
		createPayment,
		getPayment,
		listPayments,
		getPaymentHistory,
	)

	// gRPC Server
	grpcServer := grpcHandler.NewServer(paymentHandler)

	return &Application{
		GRPCServer: grpcServer,
		Postgres:   postgresDB,
		Mongo:      mongoClient,
	}, nil
}

func (app *Application) Close(ctx context.Context) error {
	if app == nil {
		return nil
	}

	var shutdownErrors []error

	// gRPC graceful shutdown
	if app.GRPCServer != nil {
		stopped := make(chan struct{})

		go func() {
			app.GRPCServer.GracefulStop()
			close(stopped)
		}()

		select {
		case <-stopped:
			// Graceful shutdown completed.

		case <-ctx.Done():
			// Force shutdown if graceful shutdown exceeds the deadline.
			app.GRPCServer.Stop()
			<-stopped

			shutdownErrors = append(
				shutdownErrors,
				fmt.Errorf("grpc graceful shutdown: %w", ctx.Err()),
			)
		}
	}

	// PostgreSQL
	if app.Postgres != nil {
		app.Postgres.Close()
	}

	// MongoDB
	if app.Mongo != nil {
		if err := app.Mongo.Disconnect(ctx); err != nil {
			shutdownErrors = append(
				shutdownErrors,
				fmt.Errorf("disconnect mongo: %w", err),
			)
		}
	}

	return errors.Join(shutdownErrors...)
}
