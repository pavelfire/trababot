package main

import (
	"context"
	"flag"
	"log"

	tgClient "trababot/clients/telegram"
	event_consumer "trababot/consumer/event-consumer"
	"trababot/events/telegram"

	// "trababot/storage/files"
	"trababot/storage/sqlite"
)

const (
	tgBotHost = "api.telegram.org"
	// storagePath = "files_storage"
	sqliteStoragePath = "data/sqlite/storage.db"
	batchSize         = 100
)

func main() {
	// s:=files.New(storagePath)
	s, err := sqlite.New(sqliteStoragePath)
	if err != nil {
		log.Fatalf("can't init storage: %s", err)
	}

	if err := s.Init(context.TODO()); err != nil {
		log.Fatal("can't init storage: ", err)
	}

	eventsProcessor := telegram.New(
		tgClient.New(tgBotHost, mustToken()),
		s,
	)
	log.Print("service started")

	consumer := event_consumer.New(eventsProcessor, eventsProcessor, batchSize)
	if err := consumer.Start(); err != nil {
		log.Fatal("service is stopped", err)
	}
}

func mustToken() string {
	token := flag.String("tg-bot-token", "", "Token for the telegram bot")
	flag.Parse()
	if *token == "" {
		log.Fatal("token is required")
	}
	return *token
}
