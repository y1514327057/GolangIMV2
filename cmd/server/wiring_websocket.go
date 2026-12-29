package main

import (
	"golangim/internal/httpapi/handler"
	"golangim/internal/realtime"
)

func buildWebSocketHandler(
	appOrigin string,
) *handler.WebSocketHandler {
	connections := realtime.NewManager()

	return handler.NewWebSocketHandler(
		appOrigin,
		connections,
	)
}
