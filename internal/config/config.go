// Package config 从环境变量读取运行配置。
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config 是服务运行所需的全部配置。
type Config struct {
	AdminPassword         string
	Port                  string
	DataDir               string
	CookieSecure          bool
	TrustProxy            bool
	EnableDockerDiscovery bool
	DockerHost            string
	Warnings              []string
}

// Load 从进程环境变量读取配置。
func Load() (*Config, error) { return FromEnv(os.Getenv) }

// FromEnv 使用给定的取值函数读取配置，便于测试。
func FromEnv(get func(string) string) (*Config, error) {
	c := &Config{
		AdminPassword:         get("ADMIN_PASSWORD"),
		Port:                  strings.TrimSpace(get("PORT")),
		DataDir:               strings.TrimSpace(get("DATA_DIR")),
		CookieSecure:          parseBool(get("COOKIE_SECURE")),
		TrustProxy:            parseBool(get("TRUST_PROXY")),
		EnableDockerDiscovery: parseBool(get("ENABLE_DOCKER_DISCOVERY")),
		DockerHost:            strings.TrimSpace(get("DOCKER_HOST")),
	}
	if c.AdminPassword == "" {
		return nil, errors.New("必须设置环境变量 ADMIN_PASSWORD（管理员密码）")
	}
	if len(c.AdminPassword) < 8 {
		c.Warnings = append(c.Warnings, "ADMIN_PASSWORD 少于 8 位，公网部署建议使用更强的密码")
	}
	if c.Port == "" {
		c.Port = "3000"
	}
	if n, err := strconv.Atoi(c.Port); err != nil || n < 1 || n > 65535 {
		return nil, fmt.Errorf("PORT 无效: %q", c.Port)
	}
	if c.DataDir == "" {
		c.DataDir = "/data"
	}
	if c.DockerHost == "" {
		c.DockerHost = "unix:///var/run/docker.sock"
	}
	return c, nil
}

func parseBool(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
