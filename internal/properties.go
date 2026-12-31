package internal

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path"

	"github.com/sascha-andres/sbrdata/v2"
)

// Collect the original records as they are matched, before Markdown formatting.
type propertyDump struct {
	Contact json.RawMessage `json:"contact"`
	Calls   []sbrdata.Call  `json:"calls"`
	Sms     []sbrdata.SMS   `json:"sms"`
	Mms     []sbrdata.MMS   `json:"mms"`
}

func (app *Application) writeProperties(name string, dump *propertyDump) error {
	data, err := json.MarshalIndent(dump, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	filename := path.Join(name, name+" Data.json")
	root, err := os.OpenRoot(app.pathForFiles)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	existing, err := fs.ReadFile(root.FS(), filename)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if bytes.Equal(data, existing) {
		if app.verbose {
			log.Printf("identical: %s", filename)
		}
		return nil
	}
	if app.dryRun {
		log.Printf("would write %s", filename)
		return nil
	}

	log.Printf("replacing %s", filename)
	file, err := root.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	return errors.Join(err, file.Close())
}
