package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"mycloud-tools-admin/internal/config"
	"mycloud-tools-admin/internal/handler"
	"mycloud-tools-admin/internal/router"
	"mycloud-tools-admin/internal/service"
	"mycloud-tools-admin/internal/store"
)

func main() {
	cfg := config.Load()
	gin.SetMode(cfg.GinMode)

	st, err := store.Open(cfg)
	if err != nil {
		log.Fatalf("[fatal] 初始化数据库失败：%v", err)
	}
	defer func() {
		if closeErr := st.Close(); closeErr != nil {
			log.Printf("[warn] 关闭数据库失败：%v", closeErr)
		}
	}()

	svc := service.New(cfg, st)
	api := handler.New(cfg, svc)
	engine := router.New(cfg, st, api)

	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	counts, countErr := st.TableCounts()
	if countErr != nil {
		log.Printf("[warn] 读取数据表规模失败：%v", countErr)
	}

	log.Printf("[start] mycloud-tools-admin 监听 %s（前端 vite 代理默认指向 127.0.0.1:9020，改端口需同步 vite.config.ts）", cfg.Addr)
	log.Printf("[start] 对外路径 /api/v1/... 与 /v1/... 等价；数据库 %s；时区 %s", cfg.DBPath, cfg.Timezone)
	if len(counts) > 0 {
		log.Printf("[start] 数据表规模 %v", counts)
	}

	go func() {
		if listenErr := server.ListenAndServe(); listenErr != nil && !errors.Is(listenErr, http.ErrServerClosed) {
			log.Fatalf("[fatal] 启动 HTTP 服务失败：%v", listenErr)
		}
	}()

	// 等待 Ctrl+C / kill，收到信号后优雅关闭，避免 WAL 未落盘。
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[stop] 收到退出信号，正在关闭服务…")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("[warn] 优雅关闭超时：%v", err)
	}
	log.Println("[stop] 已退出")
}
