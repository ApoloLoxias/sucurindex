package coil

import (
	"github.com/ApoloLoxias/sucurindex/src/dataclasses"
	"github.com/ApoloLoxias/sucurindex/src/environment"
	"path"
)

func FindStoragePath(env environment.Environment, epithet dataclasses.Epithet) string {
	dir := env.MetadataStoragePath
	subDir := string(epithet.Taxon())
	file := epithet.GenericMDS()[0].Value[0] + ".md"
	return path.Join(dir, subDir, file)
}
