package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	configs "github.com/riyaskmeethal/product-aggregater-api/config"
	"github.com/riyaskmeethal/product-aggregater-api/internal/handlers"
	mockproviders "github.com/riyaskmeethal/product-aggregater-api/internal/mock_providers"
	"github.com/riyaskmeethal/product-aggregater-api/internal/repository"
	"github.com/riyaskmeethal/product-aggregater-api/internal/services"
)

func main() {

	cfg := configs.ReadConf()

	repo := repository.NewRepository()

	httpClient := mockproviders.NewHttpMockClient()

	service := services.NewProductServices(httpClient, repo, cfg.Providers)

	handler := handlers.NewProductHandler(service)

	router := handlers.NewRouter(handler)

	server := http.Server{
		Addr:    cfg.Host,
		Handler: router,
	}

	stop := make(chan os.Signal, 1)

	signal.Notify(stop, syscall.SIGTERM, os.Interrupt)

	go func() {
		log.Println("listening and serving on ", cfg.Host)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Panicln("forced stop")
	}

	log.Println("server stoped gracefully")

}
