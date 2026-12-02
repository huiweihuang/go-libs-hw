package graceful

import (
	"context"
	"fmt"
	"sync"

	"testing"
	"time"
)

type testApp struct {
	isServing bool
	rNum int
	shutDownNum int
	processNum int
	mut sync.RWMutex
	queue chan int
	ctx context.Context
	doneFunc context.CancelFunc
}

func (a *testApp) Start(ctx context.Context) context.Context {
	a.ctx, a.doneFunc = context.WithCancel(ctx)
	a.queue = make(chan int, 15)
	a.isServing = true
	go func() {
		for {
			n := <- a.queue
			a.processNum = n
			fmt.Println("process ", n)
			time.Sleep(50 * time.Millisecond)
		}
	}()
	return a.ctx
}

func (a *testApp) Serving(i int) bool {
	a.mut.Lock()
	defer a.mut.Unlock()
	if a.isServing {
		a.rNum = i
		a.queue <- i
		if i >= 100 {
			a.doneFunc()
		}
		return true
	}
	return false
}

func (a *testApp) ShutDown(ctx context.Context) {
	a.mut.Lock()
	defer a.mut.Unlock()
	for {
		if a.processNum != a.rNum {
			time.Sleep(20 * time.Millisecond)
		} else {
			break
		}
	}
	a.shutDownNum = a.rNum
	a.isServing = false
}

func TestGracefull(t *testing.T) {
	app := testApp{}
	var maxR int
	go func() {
		for i := 0; i < 200; i++ {
			yes := app.Serving(i)
			if yes {
				maxR = i
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	RunWithGracefullyExit(
		WithStart(func(ctx context.Context) context.Context {
			return app.Start(ctx)
		}),
		WithShutDown(2 * time.Second, func(ctx context.Context) error {
			app.ShutDown(ctx)
			return nil
		}),
		// WithRelease(func(ctx context.Context) {
		// 	t.Error("release")
		// }),
		// WithLogger(func(i ...interface{}) {
		// 	t.Error(i...)
		// }),
	)
	if maxR != app.processNum {
		t.Errorf("test graceful fail maxr=%d not equal processNum=%d", maxR, app.processNum)
	}
}