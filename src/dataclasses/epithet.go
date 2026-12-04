package dataclasses

type Taxon string

const (
	File       Taxon = "file"
	FileSystem Taxon = "fileSystem"
	Host       Taxon = "host"
	Machine    Taxon = "machine"
	Mount      Taxon = "mount"
	Storage    Taxon = "storage"
	Volume     Taxon = "volume"
)

var Taxa = [7]Taxon{
	File,
	FileSystem,
	Host,
	Machine,
	Mount,
	Storage,
	Volume,
}

type Epithet interface {
	Taxon() Taxon
	GenericMDS() [3]MetadataS
	SpecificMDS() []MetadataS
}
