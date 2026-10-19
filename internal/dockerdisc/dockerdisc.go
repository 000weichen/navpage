// Package dockerdisc 通过 Docker Engine API 列出本机容器及其暴露的端口。
package dockerdisc

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Port 端口映射。
type Port struct {
	Private int    `json:"private"`
	Public  int    `json:"public"`
	IP      string `json:"ip"`
}

// Container 是一个可添加为书签的容器。
type Container struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
	State string `json:"state"`
	Ports []Port `json:"ports"`
	// 通过容器标签自定义：navpage.name / navpage.url
	LabelName string `json:"labelName,omitempty"`
	LabelURL  string `json:"labelUrl,omitempty"`
}

// Client Docker API 客户端。支持 unix:///var/run/docker.sock 和 tcp://host:2375（如 docker-socket-proxy）。
type Client struct {
	http *http.Client
	base string
}

// New 根据 DOCKER_HOST 创建客户端。
func New(host string) *Client {
	c := &Client{}
	switch {
	case strings.HasPrefix(host, "tcp://"), strings.HasPrefix(host, "http://"):
		c.base = "http://" + strings.TrimPrefix(strings.TrimPrefix(host, "tcp://"), "http://")
		c.http = &http.Client{Timeout: 8 * time.Second}
	default:
		path := strings.TrimPrefix(host, "unix://")
		c.base = "http://docker"
		c.http = &http.Client{
			Timeout: 8 * time.Second,
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					var d net.Dialer
					return d.DialContext(ctx, "unix", path)
				},
			},
		}
	}
	c.base = strings.TrimRight(c.base, "/")
	return c
}

// List 列出运行中的容器。
func (c *Client) List(ctx context.Context) ([]Container, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/containers/json", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("无法连接 Docker：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Docker API 返回 HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	return ParseContainers(b)
}

// ParseContainers 解析 /containers/json 的响应，只保留有 TCP 公开端口或带 navpage.url 标签的容器。
func ParseContainers(b []byte) ([]Container, error) {
	var raw []struct {
		ID     string            `json:"Id"`
		Names  []string          `json:"Names"`
		Image  string            `json:"Image"`
		State  string            `json:"State"`
		Labels map[string]string `json:"Labels"`
		Ports  []struct {
			IP          string `json:"IP"`
			PrivatePort int    `json:"PrivatePort"`
			PublicPort  int    `json:"PublicPort"`
			Type        string `json:"Type"`
		} `json:"Ports"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("解析 Docker 响应失败: %w", err)
	}
	var out []Container
	for _, r := range raw {
		c := Container{ID: r.ID, Image: r.Image, State: r.State,
			LabelName: r.Labels["navpage.name"], LabelURL: r.Labels["navpage.url"]}
		if len(c.ID) > 12 {
			c.ID = c.ID[:12]
		}
		if len(r.Names) > 0 {
			c.Name = strings.TrimPrefix(r.Names[0], "/")
		}
		seen := map[int]bool{}
		for _, p := range r.Ports {
			if p.Type != "tcp" || p.PublicPort == 0 || seen[p.PublicPort] {
				continue
			}
			seen[p.PublicPort] = true
			c.Ports = append(c.Ports, Port{Private: p.PrivatePort, Public: p.PublicPort, IP: p.IP})
		}
		sort.Slice(c.Ports, func(i, j int) bool { return c.Ports[i].Public < c.Ports[j].Public })
		if len(c.Ports) == 0 && c.LabelURL == "" {
			continue
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
