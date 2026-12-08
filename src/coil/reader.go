package coil

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ApoloLoxias/sucurindex/src/dataclasses"
	"github.com/ApoloLoxias/sucurindex/src/dataclasses/taxa"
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

// MetdatadaS-slice to MetadataV-slice
func MdSSToMdVS(mdS []dataclasses.MetadataS) ([]dataclasses.MetadataV, error) {
	mdValues := []dataclasses.MetadataV{}
	for _, md := range mdS {
		var mdV dataclasses.MetadataV
		var err error
		switch md.Kind {
		case "Id":
			mdV, err = md.ID()
			if err != nil {
				return nil, err
			}
		case "Name", "Description":
			mdV, err = md.MetadataStr()
			if err != nil {
				return nil, err
			}
		case "Paths", "Tags":
			mdV, err = md.MetadataStrS()
			if err != nil {
				return nil, err
			}
		case "Links":
			mdV, err = md.MetadataLinkS()
			if err != nil {
				return nil, err
			}
		case "Size", "Mtime":
			mdV, err = md.MetadataInt()
			if err != nil {
				return nil, err
			}
		case "Missing":
			mdV, err = md.MetadataBool()
			if err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("unknown field")
		}
		mdValues = append(mdValues, mdV)
	}

	return mdValues, nil
}

func IsFileE(mdVS []dataclasses.MetadataV) bool {
	fields := []string{"Id", "Name", "Description", "Paths",
		"Links", "Tags", "Size", "Mtime", "Missing"}
	for _, mdV := range mdVS {
		if !slices.Contains(fields, mdV.MetadataS().Kind) {
			return false
		}
	}
	return true
}

func MetadataVSToFileE(mdVS []dataclasses.MetadataV) (taxa.FileE, error) {
	fileE := taxa.FileE{}
	if !IsFileE(mdVS) {
		return fileE, fmt.Errorf("not a fileE")
	}

	for _, field := range mdVS {
		switch field.MetadataS().Kind {
		case "Name": // The bug was forgetting to add this case!
			fileE.Name = field.(dataclasses.MetadataStr)
		case "Id":
			fileE.ID = field.(dataclasses.ID)
		case "Description":
			fileE.Description = field.(dataclasses.MetadataStr)
		case "Paths":
			fileE.Paths = field.(dataclasses.MetadataStrS)
		case "Links":
			fileE.Links = field.(dataclasses.MetadataLinkS)
		case "Tags":
			fileE.Tags = field.(dataclasses.MetadataStrS)
		case "Size":
			fileE.Size = field.(dataclasses.MetadataInt)
		case "Mtime":
			fileE.Mtime = field.(dataclasses.MetadataInt)
		case "Missing":
			fileE.Missing = field.(dataclasses.MetadataBool)
		default: //for the name, or first "# NAME" field, the value is the kind?
			/*
				if field.MetadataS().Kind != "Name" { //check that it actually is name
					return fileE, fmt.Errorf("Unknown field")
				}
				fmt.Println("LOOK HERE!!! field=", field)
				fmt.Println("field.MetadataS()=", field.MetadataS())
				fileE.Name = field.(dataclasses.MetadataStr) // Now we got the name
				fmt.Println("fileE.Name=", fileE.Name)
			*/
			// actually, I just had forgot to add a case "Name"
			return taxa.FileE{}, fmt.Errorf("not fileE - unrecognized field")
		}
	}

	//note: still no guard against duplicate fields
	return fileE, nil
}

func UnserializeFileE(mdString string) (taxa.FileE, error) {
	mdSS, err := ParseMdString(mdString)
	if err != nil {
		return taxa.FileE{}, err
	}

	mdVS, err := MdSSToMdVS(mdSS)
	if err != nil {
		return taxa.FileE{}, err
	}

	fileE, err := MetadataVSToFileE(mdVS)
	return fileE, err
}
