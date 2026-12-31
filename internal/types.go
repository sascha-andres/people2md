package internal

import (
	"encoding/json"
	"errors"
	"log"
	"os"

	"github.com/sascha-andres/people2md/internal/generator"
	"github.com/sascha-andres/people2md/internal/types"
	"github.com/sascha-andres/sbrdata/v2"
)

type (

	// Application is the root of the functionality except some infrastructure stuff
	Application struct {
		memberShipsAsTag  string
		pathToContacts    string
		pathToGroups      string
		pathForFiles      string
		verbose           bool
		tagPrefix         string
		collectionFile    string
		fileExtension     string
		templateDirectory string
		templateGroup     string
		dryRun            bool
		dumpProperties    bool
	}

	Option func(application *Application) error
)

// NewApplication returns the app root
func NewApplication(opts ...Option) (*Application, error) {
	a := &Application{}
	for i := range opts {
		err := opts[i](a)
		if err != nil {
			return nil, err
		}
	}
	if a.collectionFile == "" {
		return nil, errors.New("no comm data provided")
	}
	return a, nil
}

type Contacts []types.Contact
type Groups []types.ContactGroup

func (app *Application) getContacts() (Contacts, []json.RawMessage, error) {
	data, err := os.ReadFile(app.pathToContacts)
	if err != nil {
		return nil, nil, err
	}
	var contacts []types.Contact
	log.Print("reading contacts")
	if err := json.Unmarshal(data, &contacts); err != nil {
		return nil, nil, err
	}
	// Keep fields not represented by types.Contact only when exporting them.
	var originals []json.RawMessage
	if app.dumpProperties {
		if err := json.Unmarshal(data, &originals); err != nil {
			return nil, nil, err
		}
	}
	return contacts, originals, nil
}

func (app *Application) getGroups() (Groups, error) {
	log.Print("reading groups")
	data, err := os.ReadFile(app.pathToGroups)
	if err != nil {
		return nil, err
	}
	var groups []types.ContactGroup
	if err := json.Unmarshal(data, &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

// Run executes the application
func (app *Application) Run() error {
	contacts, originals, err := app.getContacts()
	if err != nil {
		return err
	}
	groups, err := app.getGroups()
	if err != nil {
		return err
	}

	//var sms *sbrdata.Messages
	//var calls *sbrdata.Calls

	var collection *sbrdata.Collection
	if app.collectionFile != "" {
		collection, err = sbrdata.LoadCollection(app.collectionFile) // TODO this should fail if it does not exist
		if err != nil {
			return err
		}
	}

	g, err := generator.GetGenerator()
	if err != nil {
		return err
	}

	templates := &types.Templates{Directory: app.templateDirectory, Group: app.templateGroup}
	err = templates.NewTemplates(g)
	if err != nil {
		return err
	}

	for i, c := range contacts {
		var dump *propertyDump
		if app.dumpProperties {
			dump = &propertyDump{
				Contact: originals[i],
				Calls:   []sbrdata.Call{},
				Sms:     []sbrdata.SMS{},
				Mms:     []sbrdata.MMS{},
			}
		}
		if err := app.handle(types.DataReferences{
			Contact:      &c,
			PathForFiles: app.pathForFiles,
			Tags:         app.memberShipsAsTag,
			TagPrefix:    app.tagPrefix,
			Groups:       groups,
			Collection:   collection,
		}, g, templates, dump); err != nil {
			return err
		}
	}
	return nil
}
