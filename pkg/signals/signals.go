package signals

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

var (
	shutdownHandler chan error
)

func SetupSignalContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())

	shutdownHandler = make(chan error, 1)
	signalHandler := make(chan os.Signal, 2)
	signal.Notify(signalHandler, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		select {
		case e := <-shutdownHandler:
			if e != nil {
				log.Println("ERROR shutdown request received:", e)
			} else {
				log.Println("INFO shutdown request received")
			}
		case s := <-signalHandler:
			log.Println("INFO signal received", s)
		}
		cancel()

		s := <-signalHandler
		log.Println("INFO second received signal:", s)
		os.Exit(1)
	}()

	return ctx
}

func RequestShutdown(err error) bool {
	if shutdownHandler != nil {
		select {
		case shutdownHandler <- err:
			return true
		default:
		}
	}
	return false
}
