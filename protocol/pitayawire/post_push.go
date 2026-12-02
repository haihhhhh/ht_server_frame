package pitayawire

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"

	"github.com/haihhhhh/ht_server_frame/access"
	"github.com/haihhhhh/ht_server_frame/protocol"
	pitaya "github.com/topfreegames/pitaya/v2"
	"github.com/topfreegames/pitaya/v2/constants"
	pcontext "github.com/topfreegames/pitaya/v2/context"
	"github.com/topfreegames/pitaya/v2/networkentity"
	"github.com/topfreegames/pitaya/v2/session"
)

// Pitaya 的 Handler 返回值在 ResponseMID 前已序列化成 []byte。只有带附加推送的成功响应
// 才使用这个进程内封装。前两个零是保留的错误编号，第三个零不是合法 protobuf 字段。
const localReplyPrefix = "\x00\x00\x00"

type replyScopeKey struct{}
type localReply struct {
	RequestID string
	Identity  access.Identity
	Response  []byte
	Pushes    []protocol.PushPacket
}

// EnablePostPush 仅用于启用了身份管理与数字协议的网关。
func EnablePostPush(builder *pitaya.Builder, catalog *protocol.Catalog, identities *access.Manager) {
	builder.SessionPool = &replySessionPool{SessionPool: builder.SessionPool, catalog: catalog, identities: identities}
	builder.HandlerHooks.BeforeHandler.PushBack(func(ctx context.Context, arg any) (context.Context, any, error) {
		client, _ := ctx.Value(constants.SessionCtxKey).(session.Session)
		if client == nil || !client.GetIsFrontend() {
			return ctx, arg, nil
		}
		requestID, _ := pcontext.GetFromPropagateCtx(ctx, constants.RequestIDKey).(string)
		return context.WithValue(ctx, replyScopeKey{}, &localReply{RequestID: requestID}), arg, nil
	})
}

func encodeLocalReply(ctx context.Context, encoded []byte) ([]byte, error) {
	reply, _ := ctx.Value(replyScopeKey{}).(*localReply)
	if reply == nil || (len(reply.Pushes) == 0 && !bytes.HasPrefix(encoded, []byte(localReplyPrefix))) {
		return encoded, nil
	}
	reply.Response = encoded
	content, err := json.Marshal(reply)
	return append([]byte(localReplyPrefix), content...), err
}

// AttachPostPush 把内部 RPC 带回的消息交给当前请求的响应出口。
func AttachPostPush(ctx context.Context, owner access.Identity, pushes []protocol.PushPacket) error {
	reply, ok := ctx.Value(replyScopeKey{}).(*localReply)
	if !ok || reply.RequestID == "" || len(reply.Pushes) != 0 {
		return errors.New("cannot attach a post-reply push to this request")
	}
	reply.Identity = owner
	reply.Pushes = pushes
	return nil
}

type replySessionPool struct {
	session.SessionPool
	catalog    *protocol.Catalog
	identities *access.Manager
}

// 池仍持有原生 Session。仅在接收客户端的 Agent 和它的 Session 之间接入回包顺序。
func (pool *replySessionPool) NewSession(entity networkentity.NetworkEntity, frontend bool, uid ...string) session.Session {
	if !frontend {
		return pool.SessionPool.NewSession(entity, false, uid...)
	}
	writer := &replyWriter{NetworkEntity: entity, pool: pool}
	client := pool.SessionPool.NewSession(writer, true, uid...)
	writer.connectionID = client.ID()
	return client
}

type replyWriter struct {
	networkentity.NetworkEntity
	pool         *replySessionPool
	connectionID int64
}

func (writer *replyWriter) ResponseMID(ctx context.Context, mid uint, value any, isError ...bool) error {
	data, _ := value.([]byte)
	if len(isError) > 0 && isError[0] || !bytes.HasPrefix(data, []byte(localReplyPrefix)) {
		return writer.NetworkEntity.ResponseMID(ctx, mid, value, isError...)
	}
	var reply localReply
	// 同时核对本次原生请求编号；手写处理器返回的普通字节保持原样。
	requestID, _ := pcontext.GetFromPropagateCtx(ctx, constants.RequestIDKey).(string)
	if requestID == "" || json.Unmarshal(data[len(localReplyPrefix):], &reply) != nil || reply.RequestID != requestID {
		return writer.NetworkEntity.ResponseMID(ctx, mid, value, isError...)
	}
	if err := writer.NetworkEntity.ResponseMID(ctx, mid, reply.Response); err != nil {
		return err
	}
	for _, push := range reply.Pushes {
		if writer.pool.identities == nil || reply.Identity.ConnectionID != writer.connectionID {
			return access.ErrUnauthenticated
		}
		if !writer.pool.identities.IsCurrent(reply.Identity) {
			return access.ErrUnauthenticated
		}
		route, ok := writer.pool.catalog.MessageName(push.MessageID)
		if !ok {
			return errors.New("post-reply push message ID is not registered")
		}
		if err := writer.NetworkEntity.Push(route, push.Payload); err != nil {
			return err
		}
	}
	return nil
}
