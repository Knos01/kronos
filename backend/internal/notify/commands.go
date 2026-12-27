package notify

import (
	"context"
	"strings"
)

// Command is a command of the chat, such as /stato.
type Command struct {
	Name string // with the slash, in lower case
	// Description is what the household reads next to the name. A command
	// without one works, but is not listed.
	Description string
	Answer      func(ctx context.Context) Message
}

// Commands are the commands of the chat, in the order they are listed.
type Commands []Command

// Find returns the command called name.
func (c Commands) Find(name string) (Command, bool) {
	for _, command := range c {
		if command.Name == name {
			return command, true
		}
	}
	return Command{}, false
}

// Listed returns the commands that the household is told about.
func (c Commands) Listed() Commands {
	var listed Commands
	for _, command := range c {
		if command.Description != "" {
			listed = append(listed, command)
		}
	}
	return listed
}

// WithHelp adds /aiuto, which lists the commands (FR-064), and /help, the name
// that other bots use for it.
func (c Commands) WithHelp() Commands {
	var all Commands
	help := func(context.Context) Message {
		var lines []string
		for _, command := range all.Listed() {
			lines = append(lines, command.Name+" - "+command.Description)
		}
		return Message{Text: "Cosa puoi chiedermi:\n\n" + strings.Join(lines, "\n")}
	}
	all = append(all, c...)
	all = append(all, Command{Name: "/aiuto", Description: "questo elenco", Answer: help}, Command{Name: "/help", Answer: help})
	return all
}
