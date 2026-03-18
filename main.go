package main

func main(){
	t:= mustToken()
	
}

func mustToken()string{
	token := flag.String("token-bot-token", "", "Token for the telegram bot")
	flag.Parse()
	if *token == ""{
		log.Fatal("token is required")
	}
	return *token
}