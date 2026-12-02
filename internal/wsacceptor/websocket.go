package wsacceptor

import (
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/topfreegames/pitaya/v2/acceptor"
)

// Config 包含监听地址、每条消息的读取上限，以及每个连接的发送限制。
type Config struct {
	Address            string
	MaxMessageBytes    int64
	MaxPendingMessages int
	MaxPendingBytes    int64
	WriteTimeout       time.Duration
	// 发送超限时读取 app 对外公开的错误变量，所有连接共用同一个错误值。
	SlowConnectionError *error
}

type limitedWS struct {
	listener    net.Listener
	server      *http.Server
	connections chan acceptor.PlayerConn
	done        chan struct{}
	stop        sync.Once
	running     atomic.Bool
	config      Config
	upgrader    websocket.Upgrader
}

// New 在升级连接时设置读取上限，并为每个 Pitaya 连接装配独立发送队列。
func New(cfg Config) (acceptor.Acceptor, error) {
	listener, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return nil, err
	}
	wsAcceptor := &limitedWS{
		config:      cfg,
		listener:    listener,
		connections: make(chan acceptor.PlayerConn),
		done:        make(chan struct{}),
		// 沿用官方接入器的 Origin 行为。
		upgrader: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin:     func(*http.Request) bool { return true },
		},
	}
	wsAcceptor.server = &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		MaxHeaderBytes:    16 * 1024,
		Handler:           wsAcceptor,
	}
	return wsAcceptor, nil
}

// HTTP 升级成功后，将带独立发送队列的连接交给 Pitaya。停服期间尚未交出的连接在此关闭。
func (w *limitedWS) ServeHTTP(writer http.ResponseWriter, req *http.Request) {
	connection, err := w.upgrader.Upgrade(writer, req, nil)
	if err != nil {
		return
	}
	connection.SetReadLimit(w.config.MaxMessageBytes)
	playerConnection, err := acceptor.NewWSConn(connection)
	if err != nil {
		_ = connection.Close()
		return
	}
	queuedConnection := newSendQueue(playerConnection, w.config)
	select {
	case w.connections <- queuedConnection:
	case <-w.done:
		_ = queuedConnection.Close()
	}
}

func (w *limitedWS) ListenAndServe() {
	w.running.Store(true)
	defer w.running.Store(false)
	defer w.Stop()
	_ = w.server.Serve(w.listener)
}
func (w *limitedWS) Stop() {
	w.stop.Do(func() {
		close(w.done)
		_ = w.server.Close()
		_ = w.listener.Close()
	})
}
func (w *limitedWS) GetAddr() string {
	return w.listener.Addr().String()
}
func (w *limitedWS) GetConfiguredAddress() string {
	return w.config.Address
}
func (w *limitedWS) GetConnChan() chan acceptor.PlayerConn {
	return w.connections
}
func (w *limitedWS) IsRunning() bool {
	return w.running.Load()
}
func (w *limitedWS) EnableProxyProtocol() {}
