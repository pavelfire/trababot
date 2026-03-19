package main

import (
	"flag"
	"log"

	tg "trababot/clients/telegram"
)

const (
	tgBotHost = "api.telegram.org"
)

func main() {
	_ = tg.New(tgBotHost, mustToken())
}

func mustToken()string{
	token := flag.String("token-bot-token", "", "Token for the telegram bot")
	flag.Parse()
	if *token == ""{
		log.Fatal("token is required")
	}
	return *token
}