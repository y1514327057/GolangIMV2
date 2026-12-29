package realtime

import (
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Client struct {
	userID uint64
	conn   *websocket.Conn
	send   chan []byte

	mu     sync.Mutex
	closed bool
}

func NewClient(userID uint64, conn *websocket.Conn) *Client {
	return &Client{
		userID: userID,
		conn:   conn,
		send:   make(chan []byte, 16),
	}
}

// Send 尝试将消息放入队列；连接已关闭或队列已满时返回 false。
func (c *Client) Send(payload []byte) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return false
	}

	// 复制消息，避免调用方后续修改原来的字节切片。
	data := append([]byte(nil), payload...)

	select {
	case c.send <- data:
		return true
	default:
		return false
	}
}

// WriteLoop 是当前连接唯一的文字消息写入入口。
func (c *Client) WriteLoop() {
	defer c.Close()

	for payload := range c.send {
		if err := c.conn.SetWriteDeadline(
			time.Now().Add(5 * time.Second),
		); err != nil {
			return
		}

		if err := c.conn.WriteMessage(
			websocket.TextMessage,
			payload,
		); err != nil {
			slog.Debug(
				"WebSocket 写入结束",
				"user_id", c.userID,
				"error", err,
			)
			return
		}
	}
}

// Close 可以被重复调用。
func (c *Client) Close() {
	c.mu.Lock()

	if c.closed {
		c.mu.Unlock()
		return
	}

	c.closed = true
	close(c.send)
	c.mu.Unlock()

	_ = c.conn.Close()
}
