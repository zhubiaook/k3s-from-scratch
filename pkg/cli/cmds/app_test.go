package cmds

import (
	"bytes"
	"github.com/urfave/cli/v2"
	"strings"
	"testing"
)

func TestDispatch(t *testing.T) {
	for _, name := range []string{"server", "agent", "--help"} {
		var out bytes.Buffer
		action := func(role string) cli.ActionFunc {
			return func(c *cli.Context) error { out.WriteString(role); return nil }
		}
		app := NewApp(action("server"), action("agent"))
		app.Writer = &out
		if err := app.Run([]string{"k3s", name}); err != nil {
			t.Fatal(err)
		}
		if name == "--help" {
			if !strings.Contains(out.String(), "agent") || !strings.Contains(out.String(), "server") {
				t.Fatal(out.String())
			}
		} else if out.String() != name {
			t.Fatal(out.String())
		}
	}
}
