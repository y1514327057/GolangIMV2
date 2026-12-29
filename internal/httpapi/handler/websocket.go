package handler

import (
	"log/slog"
	"net/http"
	"time"
	"unicode/utf8"

	"golangim/internal/httpapi/middleware"
	"golangim/internal/realtime"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	upgrader    websocket.Upgrader
	connections *realtime.Manager
}

func NewWebSocketHandler(appOrigin string, connections *realtime.Manager) *WebSocketHandler {
	return &WebSocketHandler{
		connections: connections,
		upgrader: websocket.Upgrader{
			HandshakeTimeout: 5 * time.Second,
			CheckOrigin: func(r *http.Request) bool {
				return r.Header.Get("Origin") == appOrigin
			},
		},
	}
}

func (h *WebSocketHandler) Connect(c *gin.Context) {
	userID := middleware.UserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "请先登录",
		})
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		slog.Warn("WebSocket 升级失败", "error", err)
		return
	}

	// slog.Info("WebSocket 已连接", "user_id", userID)

	// defer func() {
	// 	conn.Close()
	// 	slog.Info("WebSocket 已断开", "user_id", userID)
	// }()
	// 当前函数退出时，关闭本次建立的连接。
	defer conn.Close()
	// 尝试登记连接。
	if !h.connections.Register(userID, conn) {
		_ = conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(
				websocket.ClosePolicyViolation,
				"account already connected",
			),
			time.Now().Add(5*time.Second),
		)
		return
	}
	slog.Info(
		"WebSocket 已登记",
		"user_id", userID,
		"online", h.connections.Count(),
	)

	// 登记成功后，函数退出时还需要清理登记表。
	defer func() {
		h.connections.Unregister(userID, conn)

		slog.Info(
			"WebSocket 已移除",
			"user_id", userID,
			"online", h.connections.Count(),
		)
	}()
	// 限制单条消息最多 4 KiB。
	conn.SetReadLimit(4 * 1024)

	for {
		// 当前原型：两分钟没有收到消息，就结束连接。
		if err := conn.SetReadDeadline(
			time.Now().Add(2 * time.Minute),
		); err != nil {
			return
		}
		// 等待客户端发来一条消息
		messageType, payload, err := conn.ReadMessage()
		if err != nil {
			slog.Debug(
				"WebSocket 读取结束",
				"user_id", userID,
				"error", err,
			)
			return
		}

		// 这一版只处理文字，忽略二进制消息。
		if messageType != websocket.TextMessage {
			continue
		}

		if !utf8.Valid(payload) {
			_ = conn.WriteControl(
				websocket.CloseMessage,
				websocket.FormatCloseMessage(
					websocket.CloseInvalidFramePayloadData,
					"invalid UTF-8",
				),
				time.Now().Add(5*time.Second),
			)
			return
		}

		if err := conn.SetWriteDeadline(
			time.Now().Add(5 * time.Second),
		); err != nil {
			return
		}

		// 把收到的消息原样发回去
		if err := conn.WriteMessage(
			websocket.TextMessage,
			payload,
		); err != nil {
			slog.Debug(
				"WebSocket 写入失败",
				"user_id", userID,
				"error", err,
			)
			return
		}
	}
}
