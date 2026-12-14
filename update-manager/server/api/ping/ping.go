package ping

import "context"

func ping(ctx context.Context, request *struct{}) (*PingResponse, error) {
	return &PingResponse{Body: PingResponseBody{Message: "pong"}}, nil
}
