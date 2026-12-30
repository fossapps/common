package workload_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"github.com/fossapps/common/pkg/workload"
)

const missingService = "missing"

func TestWithGRPC_servesUnaryCalls(t *testing.T) {
	t.Parallel()
	client := startGRPC(t)

	response, err := client.Check(t.Context(), &grpc_health_v1.HealthCheckRequest{Service: "ok"})
	require.NoError(t, err)
	assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVING, response.GetStatus())

	_, err = client.Check(t.Context(), &grpc_health_v1.HealthCheckRequest{Service: missingService})
	assert.Equal(t, codes.NotFound, status.Code(err))

	_, err = client.Check(t.Context(), &grpc_health_v1.HealthCheckRequest{Service: "panic"})
	assert.Equal(t, codes.Unknown, status.Code(err), "panics shouldn't take the server down")
}

func TestWithGRPC_servesStreamingCalls(t *testing.T) {
	t.Parallel()
	client := startGRPC(t)

	stream, err := client.Watch(t.Context(), &grpc_health_v1.HealthCheckRequest{Service: "ok"})
	require.NoError(t, err)
	response, err := stream.Recv()
	require.NoError(t, err)
	assert.Equal(t, grpc_health_v1.HealthCheckResponse_SERVING, response.GetStatus())

	stream, err = client.Watch(t.Context(), &grpc_health_v1.HealthCheckRequest{Service: missingService})
	require.NoError(t, err)
	_, err = stream.Recv()
	assert.Equal(t, codes.NotFound, status.Code(err))
}

func TestToStatus(t *testing.T) {
	t.Parallel()
	withCode := func(code any) error {
		return &gqlerror.Error{Message: "failed", Extensions: map[string]any{"code": code}}
	}
	tests := map[string]struct {
		err  error
		want codes.Code
	}{
		"graphql error with a gRPC code":     {err: withCode("NOT_FOUND"), want: codes.NotFound},
		"code in lowercase":                  {err: withCode("not_found"), want: codes.NotFound},
		"wrapped graphql error":              {err: fmt.Errorf("wrapped: %w", withCode("NOT_FOUND")), want: codes.NotFound},
		"graphql error with an unknown code": {err: withCode("NOPE"), want: codes.Internal},
		"graphql error without a code":       {err: &gqlerror.Error{Message: "failed"}, want: codes.Internal},
		"any other error":                    {err: errors.New("failed"), want: codes.Internal},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, test.want, workload.ToStatus(test.err).Code())
		})
	}
}

func startGRPC(t *testing.T) grpc_health_v1.HealthClient {
	t.Helper()
	port := freePort(t)
	start(t, newWorkload(http.NewServeMux()).WithGRPC(t.Context(), []workload.ProtoService{
		{Description: &grpc_health_v1.Health_ServiceDesc, Implementation: stubService{}},
	}, *port))
	waitForPort(t, *port)

	conn, err := grpc.NewClient(
		fmt.Sprintf("localhost:%d", *port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, conn.Close()) })

	return grpc_health_v1.NewHealthClient(conn)
}

// stubService uses the health service that ships with gRPC, to avoid generating code just for tests.
type stubService struct {
	grpc_health_v1.UnimplementedHealthServer
}

func (stubService) Check(
	_ context.Context, request *grpc_health_v1.HealthCheckRequest,
) (*grpc_health_v1.HealthCheckResponse, error) {
	return respond(request)
}

func (stubService) Watch(request *grpc_health_v1.HealthCheckRequest, stream grpc_health_v1.Health_WatchServer) error {
	response, err := respond(request)
	if err != nil {
		return err
	}

	return stream.Send(response)
}

func respond(request *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	switch request.GetService() {
	case missingService:
		return nil, &gqlerror.Error{Message: "missing", Extensions: map[string]any{"code": "NOT_FOUND"}}
	case "panic":
		panic("intentional panic")
	default:
		return &grpc_health_v1.HealthCheckResponse{Status: grpc_health_v1.HealthCheckResponse_SERVING}, nil
	}
}
