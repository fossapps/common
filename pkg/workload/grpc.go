package workload

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"

	"buf.build/go/protovalidate"
	"github.com/fossapps/common/pkg/logger"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	protovalidatemiddleware "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/protovalidate"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

type ProtoService struct {
	Description    *grpc.ServiceDesc
	Implementation any
}

func InterceptorLogger(logger *slog.Logger) logging.Logger {
	return logging.LoggerFunc(func(ctx context.Context, level logging.Level, msg string, fields ...any) {
		logger.Log(ctx, slog.Level(level), msg, fields...)
	})
}

func LifecycleLogLevel(codes.Code) logging.Level {
	return logging.LevelDebug
}

func UnaryErrorInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		resp, err := handler(ctx, req)
		if err != nil {
			return nil, ToStatus(err).Err()
		}

		return resp, nil
	}
}

func StreamErrorInterceptor() grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		err := handler(srv, ss)
		if err != nil {
			return ToStatus(err).Err()
		}

		return nil
	}
}
func ToStatus(err error) *status.Status {
	// first, figure out if the error is of type gqlerr, if not then we can simply return unknown.
	targetErr := &gqlerror.Error{}
	isGqlErrorType := errors.As(err, &targetErr)
	if !isGqlErrorType {
		return status.New(codes.Internal, err.Error())
	}
	code, ok := targetErr.Extensions["code"].(string)
	if !ok {
		return status.New(codes.Internal, err.Error())
	}

	var grpcStatusErr interface{ GRPCStatus() *status.Status }
	if errors.As(err, &grpcStatusErr) {
		grpcStatus := grpcStatusErr.GRPCStatus()
		if grpcStatus != nil && grpcStatus.Code() != codes.OK {
			return grpcStatus
		}
	}
	grpcCode, err := parseCode(code)
	if err != nil {
		return status.New(codes.Internal, err.Error())
	}

	return status.New(grpcCode, targetErr.Message)
}

func parseCode(s string) (codes.Code, error) {
	var code codes.Code
	err := code.UnmarshalJSON([]byte(`"` + strings.ToUpper(strings.TrimSpace(s)) + `"`))
	if err != nil {
		return code, fmt.Errorf("error parsing code: %w", err)
	}

	return code, nil
}

func (w *Workload) WithGRPC(ctx context.Context, services []ProtoService, port uint) *Workload {
	validator, err := protovalidate.New()
	if err != nil {
		panic(fmt.Errorf("failed to initialize proto validator: %w", err))
	}
	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()), // Enable OpenTelemetry tracing
		grpc.ChainUnaryInterceptor(
			recovery.UnaryServerInterceptor(recovery.WithRecoveryHandler(func(p any) error {
				return status.Errorf(codes.Unknown, "panic triggered: %v", p)
			})),
			protovalidatemiddleware.UnaryServerInterceptor(validator), // Validate incoming messages
			UnaryErrorInterceptor(),
			logging.UnaryServerInterceptor(
				InterceptorLogger(w.logger),
				logging.WithLogOnEvents(logging.StartCall, logging.FinishCall),
				logging.WithLevels(LifecycleLogLevel),
			),
		),
		grpc.ChainStreamInterceptor(
			recovery.StreamServerInterceptor(recovery.WithRecoveryHandler(func(p any) error {
				return status.Error(codes.Unknown, "panic triggered")
			})),
			protovalidatemiddleware.StreamServerInterceptor(validator), // Validate incoming messages
			StreamErrorInterceptor(),
			logging.StreamServerInterceptor(
				InterceptorLogger(w.logger),
				logging.WithLevels(LifecycleLogLevel),
			),
		),
	)
	// Enable reflection if it's running through a go source, update this.
	if os.Getenv("KUBERNETES_SERVICE_HOST") == "" {
		reflection.Register(grpcServer)
	}
	for _, svc := range services {
		grpcServer.RegisterService(svc.Description, svc.Implementation)
	}
	w.add(func() error { //nolint:contextcheck // we want to gracefully stop, not when parent ctx is done
		lc := net.ListenConfig{}
		lis, err := lc.Listen(
			context.Background(),
			"tcp",
			fmt.Sprintf(":%d", port),
		)
		if err != nil {
			return fmt.Errorf("grpc: failed to listen: %w", err)
		}

		return grpcServer.Serve(lis)
	}, func(interruptReason error) {
		logger.FromContext(ctx).Warn("grpc server interrupted", "interrupt_reason", interruptReason)
		grpcServer.GracefulStop()
	})

	return w
}
