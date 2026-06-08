package main

import (
	"log"

	"github.com/vulnmgr/vulnmgr/internal/config"
	"github.com/vulnmgr/vulnmgr/internal/db"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if err := db.Init(cfg); err != nil {
		log.Fatalf("init db: %v", err)
	}
	log.Println("seed completed")
}
