package coil

import (
	"strings"

	"github.com/ApoloLoxias/sucurindex/src/dataclasses"
	//"github.com/ApoloLoxias/sucurindex/src/dataclasses/taxa"
)

/*
func ReadFileE(fileEpithetString string, id dataclasses.ID) string {
	fileEpithet := taxa.FileE{}
	fileEpithet.ID = id

	parts := strings.Split(fileEpithetString, delimiter)
	generic := parts[0]
	specific := parts[1]

	subs := strings.SplitN(generic, "\n", 2)
	nameString := subs[0][1:]
	descriptionString := subs[1][8:]
	fileEpithet.Name = dataclasses.MetadataStr{"Name", nameString}
	fileEpithet.Description = dataclasses.MetadataStr{"Description", descriptionString}

}
*/

func ParseMdString(mdString string) []dataclasses.MetadataS {
	var md []dataclasses.MetadataS

	parts := strings.Split(mdString, delimiter)
	generic := parts[0]
	specific := parts[1]

	parts = strings.SplitN(generic, "\n", 2)
	nameString := parts[0][2:]
	nameMd := dataclasses.MetadataS{Kind: "Name", Value: []string{nameString}}
	md = append(md, nameMd)

	descriptionString := parts[1]
	descriptionMd := dataclasses.MetadataS{Kind: "Description", Value: []string{descriptionString}}
	md = append(md, descriptionMd)

	blocks := strings.Split(specific, "\n### ")
	for _, block := range blocks {
		lines := strings.Split(block, "\n")
		var kindString string
		var valueStringSlice []string
		for i, line := range lines {
			if i == 0 {
				kindString = line
			} else {
				valueStringSlice = append(valueStringSlice, line)
			}
		}
		blockMD := dataclasses.MetadataS{
			Kind:  kindString,
			Value: valueStringSlice,
		}
		md = append(md, blockMD)
	}

	return md
}
