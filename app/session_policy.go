package app

// SessionPolicy 指定处理请求前需要检查的玩家身份。调用方必须显式选择一种规则。
type SessionPolicy uint8

const (
	// NoSessionRequired 允许没有玩家会话的请求，例如登录前验证凭据。
	NoSessionRequired SessionPolicy = iota + 1
	// ClientSession 从当前网关的客户端连接取得已绑定的身份。
	ClientSession
	// OnlineRPCSession 要求调用服务传来用于在线操作的玩家身份。
	OnlineRPCSession
	// DisconnectRPCSession 只接受调用服务传来的下线通知身份。
	DisconnectRPCSession
)

func (policy SessionPolicy) validFor(cluster *ClusterConfig) bool {
	switch policy {
	case NoSessionRequired:
		return true
	case ClientSession:
		return cluster == nil || cluster.Frontend
	case OnlineRPCSession, DisconnectRPCSession:
		return cluster != nil
	default:
		return false
	}
}
