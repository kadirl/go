package main

import (
	"hw3/internal/config"
	"hw3/internal/server"
	"log"
	"time"

	_ "hw3/cmd/docs"
)


func main() {
	var err error
	time.Local, err = time.LoadLocation("Asia/Almaty")
	if err != nil {
		log.Printf("error loading '%s': %v\n", time.Local, err)
	}

	conf, err := config.NewAppConfig()
	if err != nil {
		log.Fatal("[app] Ошибка при инициализации конфигурации приложения: ", err)
	}

	httpServer, err := server.NewServer(conf)
	if err != nil {
		log.Fatal("Ошибка при инициализации http сервера: ", err)
	}

	err = httpServer.RunBlocking()
	if err != nil {
		log.Fatal("Ошибка при запуске http сервера: ", err)
	}
}