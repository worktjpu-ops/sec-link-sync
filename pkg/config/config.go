package config

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

// ClientConfig 客户端配置
type ClientConfig struct {
	Server struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	} `json:"server"`
	Auth struct {
		AK string `json:"ak"`
		SK string `json:"sk"`
	} `json:"auth"`
	Database struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		User     string `json:"user"`
		Password string `json:"password"`
		Database string `json:"database"`
	} `json:"database"`
	Heartbeat struct {
		Interval int `json:"interval"` // 心跳间隔，单位秒
		Timeout  int `json:"timeout"`  // 心跳超时，单位秒
	} `json:"heartbeat"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Server struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	} `json:"server"`
	Database struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		User     string `json:"user"`
		Password string `json:"password"`
		Database string `json:"database"`
	} `json:"database"`
	Heartbeat struct {
		Interval int `json:"interval"`
		Timeout  int `json:"timeout"`
	} `json:"heartbeat"`
}

// LoadClientConfig 加载客户端配置
func LoadClientConfig(ctx context.Context) (*ClientConfig, error) {
	var config ClientConfig
	if err := gcfg.Instance().MustGet(ctx, "client").Scan(&config); err != nil {
		return nil, fmt.Errorf("failed to load client config: %w", err)
	}
	return &config, nil
}

// LoadServerConfig 加载服务器配置
func LoadServerConfig(ctx context.Context) (*ServerConfig, error) {
	var config ServerConfig
	if err := gcfg.Instance().MustGet(ctx, "server").Scan(&config); err != nil {
		return nil, fmt.Errorf("failed to load server config: %w", err)
	}
	return &config, nil
}

// GetClientConfig 获取客户端配置的便捷方法
func GetClientConfig(ctx context.Context) *ClientConfig {
	config, err := LoadClientConfig(ctx)
	if err != nil {
		g.Log().Fatal(ctx, err)
	}
	return config
}

// GetServerConfig 获取服务器配置的便捷方法
func GetServerConfig(ctx context.Context) *ServerConfig {
	config, err := LoadServerConfig(ctx)
	if err != nil {
		g.Log().Fatal(ctx, err)
	}
	return config
}
