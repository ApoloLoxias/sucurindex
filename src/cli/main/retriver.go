package main

import(
	"fmt"

	"github.com/ApoloLoxias/sucurindex/src/dataclasses"
	"github.com/ApoloLoxias/sucurindex/src/coil"
	"github.com/ApoloLoxias/sucurindex/src/environment"
)

func RetrieveEpithet(id dataclasses.ID) (dataclasses.Epithet, error){
	env, err := environment.GetEnv()
	if err != nil{
		return nil, err
	}

	bytes, err := environment.RetrieveEpithetFromId(env, id)
	if err != nil{
	return nil, err
	}
	str := string(bytes)

	mdSS, err := coil.ParseMdString(str)
	if err != nil{
	return nil, err
	}
	
	mdVS, err := coil.MdSSToMdVS(mdSS)
	if err != nil{
	return nil, err
	}
	mdVS = append(mdVS, id)

	switch coil.MetadataVSKind(mdVS){
	case dataclasses.File:
		return coil.MetadataVSToFileE(mdVS)
	default: //taxonErr
		return nil, fmt.Errorf("Epithet string is of unnkown or unimplementeded taxon")
	}
	}


