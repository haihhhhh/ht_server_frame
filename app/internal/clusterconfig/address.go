// Package clusterconfig 校验启动时的集群地址，不连接 NATS 或 etcd。
package clusterconfig

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
)

const etcdURLScheme = "http"

// ValidateEndpoints 仅接受回环或私网 IP，错误中不包含地址或凭据。
func ValidateEndpoints(nats, etcd string) error {
	if !validNATSEndpoints(nats) {
		return errors.New("app: invalid private NATS endpoints")
	}
	endpoint, err := url.Parse(etcd)
	if err != nil || endpoint.Scheme != etcdURLScheme || endpoint.User != nil || !validAddress(endpoint) {
		return errors.New("app: invalid private etcd endpoint")
	}
	return nil
}

// 多个 NATS 地址以逗号分隔，校验后仍将原配置交给 Pitaya。
func validNATSEndpoints(raw string) bool {
	addresses := strings.Split(raw, ",")
	if len(addresses) > 16 {
		return false
	}
	for _, address := range addresses {
		endpoint, err := url.Parse(strings.TrimSpace(address))
		if err != nil || (endpoint.Scheme != "nats" && endpoint.Scheme != "tls") || !validAddress(endpoint) {
			return false
		}
		if endpoint.User != nil {
			password, ok := endpoint.User.Password()
			if endpoint.User.Username() == "" || !ok || password == "" {
				return false
			}
		}
	}
	return true
}

func validAddress(endpoint *url.URL) bool {
	ip := net.ParseIP(endpoint.Hostname())
	port, err := strconv.Atoi(endpoint.Port())
	return (ip.IsLoopback() || ip.IsPrivate()) &&
		err == nil && port >= 1 && port <= 65535 &&
		endpoint.Path == "" && endpoint.RawQuery == "" && endpoint.Fragment == ""
}
