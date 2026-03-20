package main

import (
	"flag"
	"log"

	tgClient "trababot/clients/telegram"
	"trababot/consumer/event-consumer"
	"trababot/events/telegram"
	"trababot/storage/files"
)

const (
	tgBotHost   = "api.telegram.org"
	storagePath = "files_storage"
	batchSize   = 100
)

func main() {
	eventsProcessor := telegram.New(
		tgClient.New(tgBotHost, mustToken()),
		files.New(storagePath),
	)
	log.Print("service started")

	consumer:=event_consumer.New(eventsProcessor, eventsProcessor, batchSize)
	if err:=consumer.Start();err!=nil{
		log.Fatal("service is stopped",err)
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
