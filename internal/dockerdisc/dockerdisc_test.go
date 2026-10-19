package dockerdisc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const sample = `[
 {"Id":"abcdef1234567890","Names":["/portainer"],"Image":"portainer/portainer-ce","State":"running","Labels":{},
  "Ports":[{"IP":"0.0.0.0","PrivatePort":9443,"PublicPort":9443,"Type":"tcp"},{"IP":"::","PrivatePort":9443,"PublicPort":9443,"Type":"tcp"},{"PrivatePort":8000,"Type":"tcp"}]},
 {"Id":"111","Names":["/internal-db"],"Image":"postgres","State":"running","Ports":[{"PrivatePort":5432,"Type":"tcp"}]},
 {"Id":"222","Names":["/alist"],"Image":"xhofe/alist","State":"running","Labels":{"navpage.name":"网盘"},
  "Ports":[{"IP":"0.0.0.0","PrivatePort":5244,"PublicPort":5244,"Type":"tcp"},{"IP":"0.0.0.0","PrivatePort":53,"PublicPort":53,"Type":"udp"}]},
 {"Id":"333","Names":["/traefik-app"],"Image":"app","State":"running","Labels":{"navpage.url":"https://app.example.com"},"Ports":[]}
]`

func TestParseContainers(t *testing.T) {
	cs, err := ParseContainers([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 3 {
		t.Fatalf("应过滤掉没有公开端口的容器: %+v", cs)
	}
	if cs[0].Name != "alist" || cs[0].LabelName != "网盘" || len(cs[0].Ports) != 1 || cs[0].Ports[0].Public != 5244 {
		t.Errorf("alist: %+v", cs[0])
	}
	if cs[1].Name != "portainer" || len(cs[1].Ports) != 1 || cs[1].ID != "abcdef123456" {
		t.Errorf("portainer 端口应去重: %+v", cs[1])
	}
	if cs[2].LabelURL != "https://app.example.com" {
		t.Errorf("标签 URL: %+v", cs[2])
	}
}

func TestListOverTCP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/containers/json" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(sample))
	}))
	defer srv.Close()
	c := New("tcp://" + strings.TrimPrefix(srv.URL, "http://"))
	cs, err := c.List(context.Background())
	if err != nil || len(cs) != 3 {
		t.Fatalf("%v %+v", err, cs)
	}
}
