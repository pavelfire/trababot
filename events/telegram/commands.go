package telegram

const (
	RndCmd   = "/rnd"
	StartCmd = "/start"
	HelpCmd  = "/help"
)

func (p *ProcessorTg) doCmd(text string, chatID int, username string) error {
	text = strings.TrimSpace(text)

	log.Printf("got new command: '%s' from '%s'", text, username)

	if isAddCmd(text) {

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

func (p *ProcessorTg) savePage(chatID int, pageUrl string, username string) (err error) {
	defer func() { err = e.WrapIfErr("can't do command: save page", err) }()

	page := &storage.Page{
		URL:      pageUrl,
		UserName: username,
	}

	isExists, err := p.storage.IsExists(page)
	if err != nil {
		return err
	}
	if isExists {
		return p.tg.SendMessage(chatID, msgAlreadyExists)
	}

	if err := p.storage.Save(page); err != nil {
		return err
	}

	if err := p.tg.SendMessage(chatID, msgSaved); err != nil {
		return err
	}
	return nil
}

func (p *ProcessorTg) SendRandom(chatID int, username string) (err error) {
	defer func() { err = e.WrapIfErr("can't do cammand: send random page", err) }()

	page, err := p.storage.PickRandom(username)
	if err != nil && !errors.Is(err, files.storage.ErrNoSavedPages) {
		return err
	}

	if err != nil {
		return p.tg.SendMessage(chatID, msgNoSavedPages)
	}
}

func isAddCmd(text string) bool {
	return isUrl(text)
}

func isUrl(text string) bool {
	return strings.HasPrefix(text, "http")
}
