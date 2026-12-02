package graceful

import (
	"context"
	"net/http"
	"os"
)

func RunHttpServer(server *http.Server, opts ...Option) {
	opList := make([]Option, 0, len(opts) + 1)
	opList = append(opList, opts...)
	opList = append(
		opList, 
		func(alc *appLifeCycle) {
			alc.start = func(ctx context.Context) context.Context {
				if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					alc.logFunc("application start err: ", err)
					defer os.Exit(1)
				}
				return ctx
			}
			alc.shutdown = server.Shutdown
		},
	)
	RunWithGracefullyExit(opList...)
}