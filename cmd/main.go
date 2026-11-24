package main

import (
	"fmt"
	"log"

	"url.sortener/iternal/config"
	"url.sortener/iternal/database"
	"url.sortener/iternal/handler"
	"url.sortener/iternal/repository"
	"url.sortener/iternal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(cfg)

	mongoDB, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}

	urlRepo := repository.NewURLRepository(
		mongoDB.Database(cfg.MongoDatabase),
	)

	shortenService := service.NewShortenService(
		urlRepo,
		cfg.ShortCodeLen,
		cfg.BaseURL,
	)

	router := handler.NewHandler(shortenService)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
