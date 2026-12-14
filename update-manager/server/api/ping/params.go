package ping

// PingResponse is the response of the ping endpoint.
type PingResponse struct {
	Body PingResponseBody
}

// PingResponseBody is the body of the ping response.
type PingResponseBody struct {
	Message string `json:"message" example:"pong" doc:"Always 'pong' when the server is reachable"`
}
