package main

import (
	"fmt"
	"log"

	"url.sortener/iternal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(cfg)
}
