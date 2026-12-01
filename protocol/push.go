package protocol

// PushPacket 保存已经编码的独立推送，可随内部 RPC 响应一起带回原网关。
type PushPacket struct {
	MessageID uint16
	Payload   []byte
}
