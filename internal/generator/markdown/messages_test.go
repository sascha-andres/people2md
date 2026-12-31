package markdown

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sascha-andres/people2md/internal/types"
)

func TestMessageDirections(t *testing.T) {
	data := types.Elements{MessageData: types.MessageList{
		{Date: "Monday", Direction: "sent", Text: "Hello"},
		{Date: "Tuesday", Direction: "received", Text: "Hi"},
	}}
	var output bytes.Buffer
	tmpl := new(MarkdownData).GetTemplate(types.MessagesTemplate)
	if err := tmpl.Execute(&output, data); err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{"|Monday|outgoing|Hello|", "|Tuesday|incoming|Hi|"} {
		if !strings.Contains(output.String(), row) {
			t.Errorf("missing %q in message log:\n%s", row, output.String())
		}
	}
}
