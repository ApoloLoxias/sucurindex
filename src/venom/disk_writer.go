package venom

import (
	"errors"
	"io/fs"
	"os"
	"path"

	"github.com/ApoloLoxias/sucurindex/src/coil"
	"github.com/ApoloLoxias/sucurindex/src/dataclasses"
	"github.com/ApoloLoxias/sucurindex/src/environment"
)

func StoreEpithetString(filePath string, epithetString string) error {
	err := os.WriteFile(filePath, []byte(epithetString), 0666)
	return err
}

func BurnEpithet(epithet dataclasses.Epithet) error {
	env, err := environment.GetEnv()
	if err != nil {
		return err
	}
	path := coil.FindStoragePath(env, epithet)
	epithetString := coil.WriteEpithet(epithet)
	err = StoreEpithetString(path, epithetString)
	return err
}

/* ---------------------------------- */

func InitEnviornment() error {
	env, err := environment.GetEnv()
	if err != nil {
		return err
	}

	err = os.MkdirAll(env.MetadataStoragePath, 0777)
	if err != nil {
		if !errors.Is(err, fs.ErrExist) {
			return err
		}
	}

	for _, taxon := range dataclasses.Taxa {
		dir := string(taxon)
		dirPath := path.Join(env.MetadataStoragePath, dir)
		err = os.Mkdir(dirPath, 0777)
		if err != nil {
			if !errors.Is(err, fs.ErrExist) {
				return err
			}
		}
	}

	return nil
}
