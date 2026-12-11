package coil

import (
	"github.com/ApoloLoxias/sucurindex/src/dataclasses"
	"path/filepath"
)

func FindStoragePath(env dataclasses.Environment, epithet dataclasses.Epithet) string {
	dir := env.MetadataStoragePath
	subDir := string(epithet.Taxon())
	file := epithet.GenericMDS()[0].Value[0] + ".md"
	return filepath.Join(dir, subDir, file)
}

func FindStoragePathsFromId(env dataclasses.Environment, id dataclasses.ID) ([len(dataclasses.Taxa)]string){
	dir := env.MetadataStoragePath
	var paths [len(dataclasses.Taxa)]string
	
	for i, taxon := range dataclasses.Taxa{
		paths[i] = filepath.Join(dir, string(taxon), id.String()+".md")
	}

	return paths
}
