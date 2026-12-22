package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/ritchieridanko/apotekly/services/notification/configs"
	"github.com/ritchieridanko/apotekly/services/notification/internal/di"
	"github.com/ritchieridanko/apotekly/services/notification/internal/infra"
	"github.com/ritchieridanko/apotekly/services/shared/runtime/worker"
)

func main() {
	// Config Initialization
	cfg, err := configs.Init("./configs")
	if err != nil {
		log.Fatalln("[FATAL]:", err)
	}

	// Infra Initialization
	inf, err := infra.Init(cfg)
	if err != nil {
		log.Fatalln("[FATAL]:", err)
	}
	defer func(inf *infra.Infra) {
		if err := inf.Close(); err != nil {
			log.Println("[WARN]:", err)
		}
	}(inf)

	// DI Initialization
	ctr, err := di.Init(cfg, inf)
	if err != nil {
		log.Fatalln("[FATAL]:", err)
	}
	defer func(ctr *di.Container) {
		if err := ctr.Close(); err != nil {
			log.Println("[WARN]:", err)
		}
	}(ctr)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Background Workers Execution
	ws := []*worker.Worker{
		worker.NewWorker("subscriber-ac", ctr.RunSubscriberAC),
		worker.NewWorker("subscriber-aecr", ctr.RunSubscriberAECR),
		worker.NewWorker("subscriber-aevr", ctr.RunSubscriberAEVR),
		worker.NewWorker("subscriber-aprr", ctr.RunSubscriberAPRR),
		worker.NewWorker("event-processor-1", ctr.RunEventProcessor1),
		worker.NewWorker("event-processor-2", ctr.RunEventProcessor2),
	}

	var wg sync.WaitGroup
	for _, w := range ws {
		w.Run(ctx, &wg)
	}

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	log.Printf("[%s] is shutting down...", strings.ToUpper(cfg.App.Name))

	cancel()
	wg.Wait()
}
