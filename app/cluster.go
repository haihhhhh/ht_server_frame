package app

import (
	"errors"
	"time"

	"github.com/haihhhhh/ht_server_frame/app/internal/clusterconfig"
	"github.com/haihhhhh/ht_server_frame/execution"
	"github.com/haihhhhh/ht_server_frame/host"
	"github.com/haihhhhh/ht_server_frame/internal/discovery"
)

// ClusterConfig 设置 Pitaya 集群的节点角色、NATS 地址及 etcd 服务发现配置。
type ClusterConfig struct {
	Frontend bool
	NATS     string
	Etcd     string
	Prefix   string
}

// Validate 在建立连接前检查集群地址与服务发现前缀。
func (clusterCfg ClusterConfig) Validate() error {
	if err := clusterconfig.ValidateEndpoints(clusterCfg.NATS, clusterCfg.Etcd); err != nil {
		return err
	}
	if !validName(clusterCfg.Prefix) {
		return errors.New("app: invalid cluster prefix")
	}
	return nil
}

// NewCluster 创建集群节点。网关按 cfg.Address 监听客户端，NATS 和 etcd 地址须为回环或私网 IP。
func NewCluster(cfg Config, clusterCfg ClusterConfig, modules ...host.Entry) (*App, error) {
	if err := clusterCfg.Validate(); err != nil {
		return nil, err
	}
	return newApp(cfg, &clusterCfg, modules...)
}

// ServerIDs 返回 Pitaya 当前发现的指定类型节点，按 ID 排序；没有该类型的节点时返回空列表。
// 发现记录不是业务就绪或唯一归属证明；项目只在首次分配时使用此列表。
func (application *App) ServerIDs(serverType string) ([]string, error) {
	if !validName(serverType) || application.cluster == nil {
		return nil, execution.ErrInvalid
	}
	if application.Status().Phase != host.Ready {
		return nil, host.ErrNotReady
	}
	return discovery.ServerIDs(application.native, serverType)
}

// ServerID 返回本次运行的原生实例 ID；实例尚未创建时返回空字符串，停服期间仍可读取。
func (application *App) ServerID() string {
	application.mu.Lock()
	defer application.mu.Unlock()
	if application.native == nil {
		return ""
	}
	return application.native.GetServerID()
}

type DependencyStatus struct {
	NATSConnected         bool
	DiscoveryAvailable    bool
	DiscoveryCheckedUntil time.Time
}

// Dependencies 返回最近观察值，不触发网络探测；缓存过期或尚未探测时发现状态为不可用。
func (application *App) Dependencies() DependencyStatus {
	select {
	case <-application.ready:
	default:
		return DependencyStatus{}
	}
	select {
	case <-application.done:
		return DependencyStatus{}
	default:
	}
	if application.cluster == nil {
		return DependencyStatus{}
	}
	status := DependencyStatus{NATSConnected: application.rpcConnection != nil && application.rpcConnection.IsConnected()}
	if application.discovery != nil {
		status.DiscoveryAvailable, status.DiscoveryCheckedUntil = application.discovery.Snapshot()
	}
	return status
}
