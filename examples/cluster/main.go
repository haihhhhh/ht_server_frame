// cluster 演示本机网关到后端的无状态请求；可选假认证不代表生产账户体系。
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/golang/protobuf/ptypes/wrappers"
	"github.com/haihhhhh/ht_server_frame/access"
	"github.com/haihhhhh/ht_server_frame/app"
	"github.com/haihhhhh/ht_server_frame/execution"
)

func run() error {
	cfg := app.DefaultConfig()
	role := flag.String("role", "gateway", "gateway 或 backend")
	testAuth := flag.Bool("test-auth", false, "启用假认证；服务连接认证由 NATS 负责")
	flag.StringVar(&cfg.Address, "addr", cfg.Address, "网关监听地址")
	clusterConfig := app.ClusterConfig{
		NATS:   "nats://127.0.0.1:14222",
		Etcd:   "http://127.0.0.1:12379",
		Prefix: "ht_local_example",
	}
	flag.StringVar(&clusterConfig.NATS, "nats", clusterConfig.NATS, "NATS 地址")
	flag.StringVar(&clusterConfig.Etcd, "etcd", clusterConfig.Etcd, "etcd 地址")
	flag.StringVar(&clusterConfig.Prefix, "prefix", clusterConfig.Prefix, "发现命名空间")
	flag.Parse()
	if *role != "gateway" && *role != "backend" {
		return fmt.Errorf("role must be gateway or backend")
	}
	clusterConfig.Frontend = *role == "gateway"
	cfg.ServerType = *role
	if !clusterConfig.Frontend {
		cfg.Address = ""
	}
	a, err := app.NewCluster(cfg, clusterConfig)
	if err != nil {
		return err
	}
	if *testAuth {
		if clusterConfig.Frontend {
			if err = a.ConfigureAuthentication(access.Options{
				Scope:       access.ScopeLocal,
				Policy:      access.ReplaceOld,
				MaxSessions: 128,
			}); err != nil {
				return err
			}
		}
		slog.Info("Test account authentication enabled for cluster example", "role", *role)
	}
	p, err := app.NewPool(a, "echo", 2, 16, 64*1024)
	if err != nil {
		return err
	}
	if *testAuth && clusterConfig.Frontend {
		_, err = app.RegisterPool(a, "login", p, func(ctx context.Context, q *wrappers.StringValue) (*wrappers.StringValue, error) {
			id, err := a.Login(ctx, func(context.Context) (string, error) {
				if q.GetValue() != "test-ticket-alice" {
					return "", access.ErrUnauthenticated
				}
				return "alice", nil
			})
			if err != nil {
				return nil, err
			}
			return &wrappers.StringValue{Value: id.UserID}, nil
		})
		if err != nil {
			return err
		}
	}
	echo, err := app.RegisterPool(a, "echo", p, func(ctx context.Context, q *wrappers.StringValue) (*wrappers.StringValue, error) {
		if len(q.Value) > 1024 {
			return nil, execution.ErrInvalid
		}
		if clusterConfig.Frontend {
			reply := new(wrappers.StringValue)
			if err := a.RPC(ctx, "backend.echo.handle", reply, q); err != nil {
				return nil, err
			}
			return reply, nil
		}
		if *testAuth {
			if _, err := access.RequireUser(ctx, q.Value); err != nil {
				return nil, err
			}
		}
		return &wrappers.StringValue{Value: "backend: " + q.Value}, nil
	})
	if err != nil {
		return err
	}
	if *testAuth {
		if err = echo.RequireSession(); err != nil {
			return err
		}
	}
	if err = a.Start(context.Background()); err != nil {
		return err
	}
	// 联调脚本从标准输出读取就绪标记、监听地址和停止标记。
	fmt.Printf("READY %s %s\n", *role, a.Address())
	input := make(chan struct{})
	go func() {
		s := bufio.NewScanner(os.Stdin)
		for s.Scan() {
			if s.Text() == "stop" {
				break
			}
		}
		close(input)
	}()
	select {
	case <-input:
	case <-a.Done():
		return fmt.Errorf("Pitaya exited before explicit shutdown completed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = a.Stop(ctx); err != nil {
		return err
	}
	fmt.Println("STOPPED")
	return nil
}
func main() {
	if err := run(); err != nil {
		slog.Error("Cluster example exited", "error", err)
		os.Exit(1)
	}
}
