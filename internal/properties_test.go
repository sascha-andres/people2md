package internal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDumpProperties(t *testing.T) {
	out := t.TempDir()
	input := func(name, content string) string {
		t.Helper()
		file := filepath.Join(out, name)
		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	contacts := input("contacts.json", `[
        {"names":[{"displayName":"Ada"}],"phoneNumbers":[{"value":"0123"}],"custom":"extra"},
        {"organizations":[{"name":"Example"}]}
    ]`)
	groups := input("groups.json", "[]")
	collection := input("collection.json", `{
        "Calls":[{"Number":"+49 123","Date":"1"},{"ContactName":"Other","Date":"2"}],
        "Sms":[{"ContactName":"Ada","Body":"0[one]\n<two>","Date":"3"},{"ContactName":"Other","Body":"unrelated","Date":"4"}],
        "Mms":[{"ContactName":"Example","Date":"5","MsgBox":"2"}]
    }`)
	run := func(opts ...Option) {
		t.Helper()
		args := []Option{WithPathForFiles(out), WithFileExtension("txt"), WithPathToContacts(contacts),
			WithPathToGroups(groups), WithCollectionFile(collection)}
		app, err := NewApplication(append(args, opts...)...)
		if err != nil {
			t.Fatal(err)
		}
		if err := app.Run(); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(out, "Ada", "Ada Data.json")
	checkAbsent := func() {
		t.Helper()
		if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("unexpected property dump or error: %v", err)
		}
	}
	run(WithDumpProperties(true), WithDryRun(true))
	if _, err := os.Stat(filepath.Join(out, "Ada")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry run created a directory or failed: %v", err)
	}
	run()
	checkAbsent()
	notes := input(filepath.Join("Ada", "Ada Notes.txt"), "personal notes")
	run(WithDumpProperties(true), WithDryRun(true))
	checkAbsent()
	run(WithDumpProperties(true))

	read := func(path string) string {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if got := read(notes); got != "personal notes" {
		t.Errorf("notes changed: %q", got)
	}
	type exported struct {
		Contact struct{ Custom string }
		Calls   []struct{ Number string }
		Sms     []struct{ Body string }
		Mms     []struct{ MsgBox string }
	}
	var ada, org exported
	if err := json.Unmarshal([]byte(read(file)), &ada); err != nil {
		t.Fatal(err)
	}
	if ada.Contact.Custom != "extra" || len(ada.Calls) != 1 || ada.Calls[0].Number != "+49 123" ||
		len(ada.Sms) != 1 || ada.Sms[0].Body != "0[one]\n<two>" || ada.Mms == nil || len(ada.Mms) != 0 {
		t.Errorf("unexpected Ada data: %+v", ada)
	}
	if err := json.Unmarshal([]byte(read(filepath.Join(out, "Example", "Example Data.json"))), &org); err != nil {
		t.Fatal(err)
	}
	if len(org.Mms) != 1 || org.Mms[0].MsgBox != "2" || len(org.Calls) != 0 || len(org.Sms) != 0 {
		t.Errorf("unexpected organization data: %+v", org)
	}
}
