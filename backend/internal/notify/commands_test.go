package notify

import (
	"context"
	"testing"
)

func TestHelpListsTheCommands(t *testing.T) {
	commands := Commands{{Name: "/stato", Description: "tutti i compiti"}, {Name: "/nascosto"}}.WithHelp()
	const want = "Cosa puoi chiedermi:\n\n/stato - tutti i compiti\n/aiuto - questo elenco"
	for _, name := range []string{"/aiuto", "/help"} {
		help, ok := commands.Find(name)
		if !ok {
			t.Errorf("no command %s", name)
			continue
		}
		if got := help.Answer(context.Background()); got.Text != want || len(got.Buttons) != 0 {
			t.Errorf("%s = %+v, want %q", name, got, want)
		}
	}
	if _, ok := commands.Find("/other"); ok {
		t.Error("found a command that does not exist")
	}
}
