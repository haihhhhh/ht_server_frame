//go:build protocol_rpc

package greeting

import (
	"context"

	"github.com/haihhhhh/ht_server_frame/app"
	"github.com/haihhhhh/ht_server_frame/examples/protocol/generated"
	"github.com/topfreegames/pitaya/v2/component"
)

// Handler 由项目手写，在收到其他服务的问候请求时生成回复。
type Handler struct{ component.Base }

func (*Handler) Hello(_ context.Context, request *protocol.HelloRequest) (*protocol.HelloResponse, error) {
	return &protocol.HelloResponse{Greeting: "Hello, " + request.GetName()}, nil
}

// Register 在接收方启动前调用。编译器在这里核对 Handler 的方法签名，生成函数按协议名注册。
func Register(application *app.App) error {
	return protocol.RegisterGreetingRemote(application, &Handler{})
}
