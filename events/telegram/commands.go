package telegram

const (
	RndCmd   = "/rnd"
	StartCmd = "/start"
	HelpCmd  = "/help"
)

func (p *ProcessorTg) doCmd(text string, chatID int, username string) error {
	text = strings.TrimSpace(text)

	log.Printf("got new command: '%s' from '%s'", text, username)

	if isAddCmd(text){

	}

	switch text {
	case RndCmd:
		return p.handleRnd(chatID, username)
	case StartCmd:
		return p.handleStart(chatID, username)
	case HelpCmd:
		return p.handleHelp(chatID, username)
	default:
		return e.Wrap("unknown command", ErrUnknownCommand)
	}
}

func (p *ProcessorTg) savePage(chatID int, pageUrl string, username string)(err error){
	defer func(){err=e.WrapIfErr("can't do command: save page", err)}()

	sendMsg:= NewMessageSender(chatID, p.tg)
	page:=&storage.Page{
		URL: pageUrl,
		UserName: username,
	}

	isExists, err:=p.storage.IsExists(page)
	if err!= nil{
		return err
	}
	if isExists{
		// return p.tg.SendMessage(chatID, msgAlreadyExists)
		return sendMsg(msgAlreadyExists)
	}

	if err:=p.storage.Save(page); err!=nil{
		return err
	}

	if err:=p.tg.SendMessage(chatID, msgSaved); err!=nil{

	}
}

//функция замыкание
func NewMessageSender(chatID int, tg *telegram.Client) func(string) error{
	return func(msg string) error{
		return tg.SendMessage(chatID, msg)
	}
}

func isAddCmd(text string)bool{
	return isUrl(text)
}

func isUrl(text string)bool{
	return strings.HasPrefix(text, "http")
}
