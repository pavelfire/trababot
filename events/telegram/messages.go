package telegram

const msgHelp = `I can save and kee you pages. Also I can offer you them to read.
In order to save the page, just send me a link to it.
In order to get a random page from your list, send me command /rnd.
Caution! After that, this page will be removed from your list.`

const msgHello = "Hi there! \n\n" + msgHelp

const (
	msgUnknownCommand = "Unknown command"
	msgNoSavedPages = "You don't have any saved pages"
	msgSaved = "Saved!"
	msgAlreadyExists = "You already have this page in your list"
)

//I'm the bot for saving pages and quotes to read them later.\n\n 
// To see the list of commands - send me /help"