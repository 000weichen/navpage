// Package notify 通过 Webhook 发送离线 / 恢复通知。
//
// 支持两种写法：
//   - 地址里带 {title} / {text} 占位符时用 GET 请求，占位符替换为转义后的内容。
//     例如 Bark：https://api.day.app/<key>/{title}/{text}
//     Telegram：https://api.telegram.org/bot<token>/sendMessage?chat_id=<id>&text={text}
//   - 不带占位符时 POST JSON {"title","text","content"}；ntfy（ntfy.sh 或自建）POST 纯文本并带 Title 头。
package notify

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Message 一条通知。
type Message struct {
	Title string
	Text  string
}

var client = &http.Client{
	Timeout:   10 * time.Second,
	Transport: &http.Transport{Proxy: http.ProxyFromEnvironment},
}

// Validate 校验 Webhook 地址，空字符串表示不发送通知。
func Validate(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if len(raw) > 1024 {
		return "", errors.New("通知地址过长")
	}
	// 占位符里的花括号不是合法 URL 字符，先替换再解析
	u, err := url.Parse(strings.NewReplacer("{title}", "t", "{text}", "t").Replace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("通知地址必须是 http(s):// 开头的完整地址")
	}
	return raw, nil
}

// Build 根据地址生成请求（不发送），便于测试。
func Build(ctx context.Context, raw string, m Message) (*http.Request, error) {
	if strings.Contains(raw, "{title}") || strings.Contains(raw, "{text}") {
		// 占位符在路径里用路径转义，在查询参数里用查询转义
		path, query, hasQuery := strings.Cut(raw, "?")
		path = strings.NewReplacer("{title}", url.PathEscape(m.Title), "{text}", url.PathEscape(m.Text)).Replace(path)
		if hasQuery {
			query = strings.NewReplacer("{title}", url.QueryEscape(m.Title), "{text}", url.QueryEscape(m.Text)).Replace(query)
			path += "?" + query
		}
		return http.NewRequestWithContext(ctx, http.MethodGet, path, nil)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if strings.Contains(u.Host, "ntfy") {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, raw, strings.NewReader(m.Text))
		if err == nil {
			// HTTP 头只能是 ASCII，中文标题按 RFC 2047 编码（ntfy 支持）
			req.Header.Set("Title", "=?UTF-8?B?"+b64(m.Title)+"?=")
		}
		return req, err
	}
	body, _ := json.Marshal(map[string]string{"title": m.Title, "text": m.Text, "content": m.Title + "\n" + m.Text})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, raw, bytes.NewReader(body))
	if err == nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, err
}

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// Send 发送通知，非 2xx 响应视为失败。
func Send(ctx context.Context, raw string, m Message) error {
	req, err := Build(ctx, raw, m)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "NavPage-Notify/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("无法连接通知服务")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("通知服务返回 HTTP %d", resp.StatusCode)
	}
	return nil
}
