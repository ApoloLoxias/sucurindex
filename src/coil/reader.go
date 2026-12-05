package coil

import (
	"fmt"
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

func ParseMdString(mdString string) ([]dataclasses.MetadataS, error) {
	var result []dataclasses.MetadataS

	if mdString == "" {
		return nil, fmt.Errorf("empty string")
	}

	generic, specific, ok := strings.Cut(mdString, delimiter)
	if !ok {
		return nil, fmt.Errorf("no delimiter")
	}
	if strings.Contains(specific, delimiter) {
		return nil, fmt.Errorf("multiple delimiters")
	}

	generic = strings.TrimSpace(generic)
	name, description, ok := strings.Cut(generic, "\n")
	name, ok = strings.CutPrefix(name, "#")
	if !ok {
		return nil, fmt.Errorf("first non-blank line is not a level1 header")
	}
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	result = append(result, dataclasses.MetadataS{
		Kind:  "Name",
		Value: []string{name},
	})
	result = append(result, dataclasses.MetadataS{
		Kind:  "Description",
		Value: []string{description},
	})

	specific, ok = strings.CutSuffix(specific, "\n---\n")
	if !ok {
		return nil, fmt.Errorf("does not end with '\n---\n'")
	}
	specific = strings.TrimSpace(specific)
	specific, ok = strings.CutPrefix(specific, "###")
	if !ok {
		return nil, fmt.Errorf("malformed first specific field")
	}
	specific = strings.TrimSpace(specific)
	specificFields := strings.SplitSeq(specific, "###")

	for field := range specificFields {
		field = strings.TrimSpace(field)
		lines := strings.Split(field, "\n")
		if lines[0] == "" {
			return nil, fmt.Errorf("unnamed field")
		}
		data := dataclasses.MetadataS{
			Kind:  lines[0],
			Value: lines[1:],
		}
		result = append(result, data)
	}

	return result, nil
}
