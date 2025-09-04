package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	config "github.com/AlexSamarskii/load-balancer/internal/config"
)

func main() {
	conf, err := config.Load()
	if err != nil {
		log.Fatal("Error laod config")
	}

	server := &http.Server{
		Addr: fmt.Sprintf(":%d", conf.Server.Port),
		//Handler: http.HandlerFunc(lb.ProxyRequest),
	}

	go func() {
		log.Println("Starting load balancer")
		err := server.ListenAndServe()
		if err != nil {
			log.Fatal("Failed to start server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Print("Shutting down servers...")
}
