package app

import (
	"context"
	"errors"
	"reflect"
	"strings"

	"github.com/golang/protobuf/proto"
	"github.com/haihhhhh/ht_server_frame/errorcode"
	"github.com/haihhhhh/ht_server_frame/execution"
	"github.com/haihhhhh/ht_server_frame/host"
	"github.com/haihhhhh/ht_server_frame/internal/rpccontext"
	"github.com/haihhhhh/ht_server_frame/observability"
	"github.com/topfreegames/pitaya/v2/component"
)

// Endpoint 的 Handle 同时符合官方 Handler 与 Remote 签名；两者共用准入与错误映射。
// 前端注册 Handler，后端注册 Remote。
type Endpoint[Q proto.Message, R proto.Message] struct {
	component.Base
	app           *App
	run           func(context.Context, Q) (any, error)
	sessionPolicy SessionPolicy
	route         string
}

// HandleRequest 在当前进程处理收到的请求，检查准入和超时，执行 fn，并将错误转换为可对外返回的形式。
// route 使用注册的组件名.方法名。policy 决定是否要求身份，以及从客户端连接还是服务间 RPC 取得身份。
// 同一状态的互斥仍由项目决定，fn 返回的响应必须与可变状态分离。
func HandleRequest[Q proto.Message, R proto.Message](ctx context.Context, application *App, route string, policy SessionPolicy, req Q, fn func(context.Context, Q) (R, error)) (R, error) {
	var zero R
	parts := strings.Split(route, ".")
	if application == nil || fn == nil || len(parts) != 2 || !validName(parts[0]) || !validName(parts[1]) {
		return zero, errorcode.Public(execution.ErrInvalid)
	}
	if reflect.TypeOf((*Q)(nil)).Elem().Kind() != reflect.Ptr || reflect.TypeOf((*R)(nil)).Elem().Kind() != reflect.Ptr {
		return zero, errorcode.Public(execution.ErrInvalid)
	}
	endpoint := Endpoint[Q, R]{
		app:           application,
		sessionPolicy: policy,
		route:         application.cfg.ServerType + "." + route,
		run: func(ctx context.Context, q Q) (any, error) {
			return fn(ctx, q)
		},
	}
	return endpoint.Handle(ctx, req)
}

// RequireSession 在启动前为注册的入口启用身份检查。网关检查客户端连接，后端检查在线 RPC 身份。
func (endpoint *Endpoint[Q, R]) RequireSession() error {
	endpoint.app.mu.Lock()
	defer endpoint.app.mu.Unlock()
	if endpoint.app.started {
		return host.ErrStarted
	}
	if endpoint.app.cluster != nil && !endpoint.app.cluster.Frontend {
		endpoint.sessionPolicy = OnlineRPCSession
		return nil
	}
	if endpoint.app.sessions == nil {
		return errors.New("app: authentication not configured")
	}
	endpoint.sessionPolicy = ClientSession
	return nil
}

// RequireSessionClosed 将后端接口限制为受信服务发送的断线通知，不能用于普通玩家操作。
func (endpoint *Endpoint[Q, R]) RequireSessionClosed() error {
	endpoint.app.mu.Lock()
	defer endpoint.app.mu.Unlock()
	if endpoint.app.started {
		return host.ErrStarted
	}
	if endpoint.app.cluster == nil || endpoint.app.cluster.Frontend {
		return errors.New("app: session-close receiver requires an authenticated backend")
	}
	endpoint.sessionPolicy = DisconnectRPCSession
	return nil
}

func (endpoint *Endpoint[Q, R]) Handle(ctx context.Context, req Q) (response R, failure error) {
	ctx, finished := observability.Begin(ctx, endpoint.app.cfg.ServerType, endpoint.route)
	defer func() {
		finished(failure)
	}()
	var zero R
	if !endpoint.sessionPolicy.validFor(endpoint.app.cluster) {
		return zero, errorcode.Public(execution.ErrInvalid)
	}
	rpcSession := endpoint.sessionPolicy == OnlineRPCSession || endpoint.sessionPolicy == DisconnectRPCSession
	// 后端的无会话 RPC 也要沿用调用方的截止时间。网关接收会话 RPC 时同样如此。
	if rpcSession || endpoint.app.cluster != nil && !endpoint.app.cluster.Frontend {
		remote, cancel, err := rpccontext.WithIncomingDeadline(ctx)
		defer cancel()
		if err != nil {
			return zero, errorcode.Public(err)
		}
		ctx = remote
	}
	lifecycleHost := endpoint.app.loadHost()
	if lifecycleHost == nil {
		return zero, errorcode.Public(host.ErrNotReady)
	}
	ctx, cancel := context.WithTimeout(ctx, endpoint.app.cfg.RequestTimeout)
	defer cancel()
	result, err := host.Call(ctx, lifecycleHost, func(ctx context.Context) (R, error) {
		return endpoint.handleAdmitted(ctx, req)
	})
	if err != nil {
		return zero, errorcode.Public(err)
	}
	return result, nil
}

// 宿主已为请求预留执行名额。在这里取得本次请求的身份，再调用注册的处理器。
func (endpoint *Endpoint[Q, R]) handleAdmitted(ctx context.Context, req Q) (R, error) {
	var zero R
	if reflect.ValueOf(req).IsNil() {
		return zero, execution.ErrInvalid
	}
	var err error
	switch endpoint.sessionPolicy {
	case ClientSession:
		ctx, err = endpoint.app.SessionContext(ctx)
	case OnlineRPCSession, DisconnectRPCSession:
		ctx, err = rpccontext.WithIncomingIdentity(ctx, endpoint.sessionPolicy == DisconnectRPCSession)
	}
	if err != nil {
		return zero, err
	}
	rawResponse, err := endpoint.run(ctx, req)
	if err != nil {
		return zero, err
	}
	response, ok := rawResponse.(R)
	if !ok || reflect.ValueOf(response).IsNil() {
		return zero, host.ErrPanic
	}
	return response, nil
}
