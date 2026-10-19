// NavPage：轻量自托管导航页。
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // scratch 镜像没有 zoneinfo，嵌入时区数据以支持 TZ 环境变量

	"navpage/internal/api"
	"navpage/internal/config"
	"navpage/internal/store"
	"navpage/internal/webui"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "serve":
		case "healthcheck":
			os.Exit(healthcheck())
		case "version", "-v", "--version":
			fmt.Println(version)
			return
		default:
			fmt.Fprintf(os.Stderr, "未知命令: %s\n用法: navpage [serve|healthcheck|version]\n", os.Args[1])
			os.Exit(2)
		}
	}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// healthcheck 供 Docker HEALTHCHECK 使用（scratch 镜像里没有 curl/wget）。
func healthcheck() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://127.0.0.1:" + port + "/api/health")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	for _, w := range cfg.Warnings {
		log.Println("警告:", w)
	}
	st, err := store.Open(cfg.DataDir)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("%w\n提示：容器以 UID 1000 运行，请确认数据目录可写，例如执行 sudo chown -R 1000:1000 ./data", err)
		}
		return err
	}
	api.Version = version
	app := api.New(cfg, st, webui.FS())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app.Start(ctx)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Printf("NavPage %s 已启动: http://0.0.0.0:%s  数据目录: %s", version, cfg.Port, cfg.DataDir)
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Println("正在关闭…")
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(sctx)
	}
	return nil
}
