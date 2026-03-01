package ui

// Logo returns the ChatJimmy ASCII banner.
func Logo() string {
	return `  ____ _       _   _ __  __ __  __ __  __
 / ___| |__   | | | |  \/  |  \/  |  \/  |
| |   | '_ \  | |_| | |\/| | |\/| | |\/| |
| |___| | | | |  _  | |  | | |  | | |  | |
 \____|_| |_| |_| |_|_|  |_|_|  |_|_|  |_|
     Taalas HC1 • ~17k tokens/sec
`
}

// CommandMenu returns the interactive mode command list.
func CommandMenu() string {
	return `Commands:
  ask <prompt>     Single question
  chat             Multi-turn (history in session)
  stream <prompt>  Stream tokens
  health           Check API
  models           List models
  clear / /clear   Reset conversation
  exit / quit      Exit

chatjimmy> `
}
