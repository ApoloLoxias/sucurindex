package taxa

import (
	"github.com/ApoloLoxias/sucurindex/src/dataclasses"
)

type HostE struct {
	ID          dataclasses.ID
	Name        dataclasses.MetadataStr
	Description dataclasses.MetadataStr
	OS          dataclasses.MetadataStr
	HostName    dataclasses.MetadataStr
	Users       dataclasses.MetadataStrS
}

func (e HostE) Taxon() dataclasses.Taxon {
	return dataclasses.Host
}

func (h HostE) GenericMDS() [3]dataclasses.MetadataS {
	id := h.ID.MetadataS()
	name := h.Name.MetadataS()
	desc := h.Description.MetadataS()

	return [3]dataclasses.MetadataS{id, name, desc}
}

func (h HostE) SpecificMDS() []dataclasses.MetadataS {
	os := h.OS.MetadataS()
	hName := h.HostName.MetadataS()
	users := h.Users.MetadataS()

	return []dataclasses.MetadataS{os, hName, users}
}
