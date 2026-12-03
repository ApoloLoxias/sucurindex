package venom

import (
	"github.com/ApoloLoxias/sucurindex/src/dataclasses"
	"github.com/ApoloLoxias/sucurindex/src/environment"
	"os"
)

func StoreEpithetString(env environment.Environment, epithetString string, epithetID dataclasses.ID) error {
	path := env.MetadataStoragePath + epithetID.String()
	err := os.WriteFile(path, []byte(epithetString), 0666)
	return err
}
