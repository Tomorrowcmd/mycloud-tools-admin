// main 包是云工具集后端的入口，负责装配配置、存储、服务与路由并启动 HTTP 服务。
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

// main 按「配置 → 存储 → 服务 → 处理器 → 路由」的顺序装配依赖，启动 HTTP 服务后
// 阻塞等待退出信号，再优雅关闭。
func main() {
	cfg := config.Load()
	// gin 的运行模式必须在创建引擎之前设置。
	gin.SetMode(cfg.GinMode)

	st, err := store.Open(cfg)
	if err != nil {
		log.Fatalf("[fatal] 初始化数据库失败：%v", err)
	}
	// 进程退出前关闭数据库连接池，确保连接优雅释放。
	defer func() {
		if closeErr := st.Close(); closeErr != nil {
			log.Printf("[warn] 关闭数据库失败：%v", closeErr)
		}
	}()

	svc := service.New(cfg, st)
	api := handler.New(cfg, svc)
	engine := router.New(cfg, st, api)

	// 显式设置 ReadHeaderTimeout，防御慢速请求头攻击（Slowloris）。
	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// 启动时打印各数据表行数，便于确认种子数据与历史导入是否生效。
	counts, countErr := st.TableCounts()
	if countErr != nil {
		log.Printf("[warn] 读取数据表规模失败：%v", countErr)
	}

	log.Printf("[start] mycloud-tools-admin 监听 %s（前端 vite 代理默认指向 127.0.0.1:9020，改端口需同步 vite.config.ts）", cfg.Addr)
	log.Printf("[start] 对外路径 /api/v1/... 与 /v1/... 等价；数据库 %s；时区 %s", cfg.SafeDBTarget(), cfg.Timezone)
	if len(counts) > 0 {
		log.Printf("[start] 数据表规模 %v", counts)
	}

	// 监听放在独立协程，主协程继续往下等待退出信号。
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
	// 最多给在途请求 5 秒处理完，超时则强制退出。
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("[warn] 优雅关闭超时：%v", err)
	}
	log.Println("[stop] 已退出")
}
