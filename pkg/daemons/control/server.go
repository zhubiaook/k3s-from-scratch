package control

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/config"
	"github.com/zhubiaook/k3s-from-scratch/pkg/daemons/executor"
	"github.com/zhubiaook/k3s-from-scratch/pkg/signals"
)

func Prepare(ctx context.Context, wg *sync.WaitGroup, cfg *config.Control) error {
	var handler http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cfg.Runtime == nil || cfg.Runtime.Handler == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte("Service Unavailable"))
			return
		}
		cfg.Runtime.Handler.ServeHTTP(w, r)
	})

	addr := fmt.Sprintf("%s:%d", cfg.BindAddress, cfg.HTTPSPort)
	server := http.Server{
		Addr:    addr,
		Handler: handler,
	}
	go func() {
		log.Println("INFO supervisor listen on:", addr)
		if err := server.ListenAndServe(); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	wg.Go(func() {
		<-ctx.Done()
		server.Shutdown(context.Background())
	})
	return nil
}

func Server(ctx context.Context) error {
	go func() {
		if err := executor.ETCD(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	go func() {
		if err := executor.APIServer(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	go func() {
		if err := executor.ControllerManager(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	go func() {
		if err := executor.Scheduler(ctx); err != nil {
			signals.RequestShutdown(err)
		}
	}()

	return nil
}
