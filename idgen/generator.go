// idgen 为持久化业务实体生成雪花 ID。etcd 只参与启动和关闭，发号在本地完成。
package idgen

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"

	"github.com/bwmarrin/snowflake"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// 启动认领和停止释放使用同一组 etcd 键。
const (
	nodeOwnerKey  = "owner"
	nodeLastIDKey = "last-id"
)

// Generator 由进程内的业务服务共享；节点占用没有租约，不会因暂时失联而转移。
type Generator struct {
	mu       sync.Mutex
	node     *snowflake.Node
	client   *clientv3.Client
	key      string
	revision int64
	lastID   int64
	closed   bool
}

// Open 在同一 etcd 集群内独占节点号。节点已被占用、时钟落后或 etcd 不可用都会返回错误。
func Open(ctx context.Context, client *clientv3.Client, nodeID int64, instance string) (*Generator, error) {
	if nodeID < 0 || nodeID > 1023 {
		return nil, fmt.Errorf("idgen: id_node must be between 0 and 1023, got %d", nodeID)
	}
	if client == nil || instance == "" {
		return nil, errors.New("idgen: etcd client and instance name are required")
	}
	node, err := snowflake.NewNode(nodeID)
	if err != nil {
		return nil, err
	}
	key := fmt.Sprintf("/ht/idgen/nodes/%d/", nodeID)
	previous, err := client.Get(ctx, key+nodeLastIDKey)
	if err != nil {
		return nil, fmt.Errorf("read last ID for generator node %d: %w", nodeID, err)
	}
	first := node.Generate().Int64()
	if first <= 0 {
		return nil, fmt.Errorf("system time for generator node %d is outside the Snowflake ID range", nodeID)
	}
	var previousRevision int64
	if len(previous.Kvs) > 0 {
		record := previous.Kvs[0]
		last, parseErr := strconv.ParseInt(string(record.Value), 10, 64)
		if parseErr != nil || last <= 0 {
			return nil, fmt.Errorf("invalid last ID for generator node %d", nodeID)
		}
		if first <= last {
			return nil, fmt.Errorf("generator node %d cannot start until its clock advances past the last ID timestamp", nodeID)
		}
		previousRevision = record.ModRevision
	}
	claim, err := client.Txn(ctx).If(
		clientv3.Compare(clientv3.Version(key+nodeOwnerKey), "=", 0),
		clientv3.Compare(clientv3.ModRevision(key+nodeLastIDKey), "=", previousRevision),
	).Then(clientv3.OpPut(key+nodeOwnerKey, instance)).Commit()
	if err != nil {
		return nil, fmt.Errorf("generator node %d claim was not confirmed: %w", nodeID, err)
	}
	if !claim.Succeeded {
		return nil, fmt.Errorf("generator node %d is in use or was just released; check %s", nodeID, key+nodeOwnerKey)
	}
	return &Generator{
		node:     node,
		client:   client,
		key:      key,
		revision: claim.Header.Revision,
		lastID:   first,
	}, nil
}

// Next 返回 64 位整数 ID，不访问网络。
func (generator *Generator) Next() (int64, error) {
	generator.mu.Lock()
	defer generator.mu.Unlock()
	if generator.closed {
		return 0, errors.New("idgen: generator is closed")
	}
	next := generator.node.Generate().Int64()
	if next <= generator.lastID {
		return 0, errors.New("idgen: refusing to issue a non-increasing ID")
	}
	generator.lastID = next
	return next, nil
}

// NextString 用十进制字符串承载同一种 ID，适用于字符串主键与客户端协议。
func (generator *Generator) NextString() (string, error) {
	id, err := generator.Next()
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(id, 10), nil
}

// Close 在业务停止后使用。停止本地发号，再原子记录最后 ID 并释放自己的占用。
func (generator *Generator) Close(ctx context.Context) error {
	generator.mu.Lock()
	defer generator.mu.Unlock()
	generator.closed = true
	result, err := generator.client.Txn(ctx).If(
		clientv3.Compare(clientv3.ModRevision(generator.key+nodeOwnerKey), "=", generator.revision),
	).Then(
		clientv3.OpPut(generator.key+nodeLastIDKey, strconv.FormatInt(generator.lastID, 10)),
		clientv3.OpDelete(generator.key+nodeOwnerKey),
	).Commit()
	if err != nil {
		return fmt.Errorf("release of generator node %s was not confirmed: %w", generator.key, err)
	}
	if !result.Succeeded {
		return fmt.Errorf("generator node %s ownership changed; refusing release", generator.key)
	}
	return nil
}
