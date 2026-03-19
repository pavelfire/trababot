package telegram

type ProcessorTg struct{
	tg *telegram.Client
	offset int
	//storage
}

func New(client *telegram.Client){
	
}