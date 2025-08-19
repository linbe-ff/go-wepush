package go_wepush

import (
	"context"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"go-wepush/wx_win"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// 6. 创建 Gin 路由引擎
	r := gin.New()
	r.Use(gin.Recovery()) // 可选：防止 panic 导致服务崩溃

	// 7. 构建 HTTP Server 实例
	srv := &http.Server{
		Addr:    ":3005",
		Handler: r,
	}
	// 8. 启动 HTTP 服务
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Println("------------------项目启动失败------------------")
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// 9. 监听系统信号，优雅退出
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	fmt.Println("------------------项目关闭------------------")

	// 10. 执行优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		fmt.Println("Server forced to shutdown:" + err.Error())
	}
}

func init() {

	go func() {
		wx_win.ConsumeMsgWindows()
	}()
}
