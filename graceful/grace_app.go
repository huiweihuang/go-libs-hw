package graceful

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type appLifeCycle struct {
	start    func(context.Context) context.Context
	shutdown func(context.Context) error
	maxWait  time.Duration
	release  func(context.Context)
	logFunc  func(...interface{})
}

type Option func(*appLifeCycle)

/**
 * 指定程序启动的函数, 将在新启协程中运行指定的函数
 */
func WithStart(startFunc func(context.Context) context.Context) Option {
	return func(alc *appLifeCycle) {
		alc.start = startFunc
	}
}

/**
 * 指定程序关闭通道的的函数，接收到退出信号后会立即调用，函数中应只关闭接收新指令或请求的通道，正在执行中的任务不应受到影响
 * maxWait 指定最长等待时间，默认30s
 */
func WithShutDown(maxWait time.Duration, shutdownFunc func(context.Context) error) Option {
	return func(alc *appLifeCycle) {
		alc.maxWait = maxWait
		alc.shutdown = shutdownFunc
	}
}

func WithMaxWait(maxWait time.Duration) Option {
	return func(alc *appLifeCycle) {
		alc.maxWait = maxWait
	}
}

/**
 * 指定完全退出后的释放逻辑函数。指定函数的程序的退出最后时机执行
 */
func WithRelease(relaseFunc func(context.Context)) Option {
	return func(alc *appLifeCycle) {
		alc.release = relaseFunc
	}
}

func WithLogger(logFunc func(...interface{})) Option {
	return func(alc *appLifeCycle) {
		alc.logFunc = logFunc
	}
}

func defaultApp() *appLifeCycle {
	app := appLifeCycle{maxWait: time.Second * 30}
	app.shutdown = func(ctx context.Context) error {
		time.Sleep(app.maxWait)
		return nil
	}
	app.logFunc = func(i ...interface{}) {
		fmt.Println(i...)
	}
	return &app
}

/**
 * 启动程序并应用优雅退出策略
 */
func RunWithGracefullyExit(opts ...Option) {
	app := defaultApp()
	for _, option := range opts {
		option(app)
	}

	quit := make(chan os.Signal, 1)

	if app.start != nil {
		// 启动程序
		go func() {
			app.logFunc("application start")
			appCtx := app.start(context.Background())
			if appCtx != nil {
				// 监听程序完毕
				go func() {
					<-appCtx.Done()
					app.logFunc("application done")
					quit <- syscall.SIGQUIT
				}()
			}
		}()
	}

	// 监听关闭信号
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	c := <-quit
	app.logFunc("application want quit; signal=", c)

	sdCtx := context.Background()
	ctx, cancel := context.WithTimeout(sdCtx, app.maxWait)
	// relase逻辑
	defer func() {
		if app.release != nil {
			app.release(context.Background())
		}
	}()
	defer cancel()

	// 关闭接收外部信号或请求通道
	go func() {
		if err := app.shutdown(sdCtx); err != nil {
			app.logFunc("application shutdown err:", err)
		}
		cancel()
	}()

	cst := time.Now()
	select {
	case <-ctx.Done():
		usageTs := time.Now().Sub(cst)
		app.logFunc("application shutdown usage:", usageTs)
	}

	// 最后的日志
	defer func() {
		defer func() {
			if err := recover(); err != nil {
				fmt.Println("application exit")
			}
		}()
		app.logFunc("application exit")
	}()
}
