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
	fields := []string{"ID", "Name", "Description", "Paths",
		"Links", "Tags", "Size", "Mtime", "Missing"}
	for _, mdV := range mdVS {
		if !slices.Contains(fields, mdV.MetadataS().Kind) {
			return false
		}
	}
	return true
}

func MetadataVSKind( mdVS []dataclasses.MetadataV) dataclasses.Taxon{
	if IsFileE(mdVS){
		return dataclasses.File
	}
	return dataclasses.Taxon("Malformed or unimplemented taxon")
}

func MetadataVSToFileE(mdVS []dataclasses.MetadataV) (taxa.FileE, error) {
	fileE := taxa.FileE{}
	if !IsFileE(mdVS) {
		return fileE, fmt.Errorf("not a fileE")
	}
	var done [9]bool

	for _, field := range mdVS {
		switch field.MetadataS().Kind {
		case "Name":
			if done[0]{
				return taxa.FileE{}, fmt.Errorf("duplicate field")
			}
			done[0] = true
			fileE.Name = field.(dataclasses.MetadataStr)
		case "ID":
			if done[1]{
				return taxa.FileE{}, fmt.Errorf("duplicate field")
			}
			done[1] = true
			fileE.ID = field.(dataclasses.ID)
		case "Description":
			if done[2]{
				return taxa.FileE{}, fmt.Errorf("duplicate field")
			}
			done[2] = true
			fileE.Description = field.(dataclasses.MetadataStr)
		case "Paths":
			if done[3]{
				return taxa.FileE{}, fmt.Errorf("duplicate field")
			}
			done[3] = true
			fileE.Paths = field.(dataclasses.MetadataStrS)
		case "Links":
			if done[4]{
				return taxa.FileE{}, fmt.Errorf("duplicate field")
			}
			done[4] = true
			fileE.Links = field.(dataclasses.MetadataLinkS)
		case "Tags":
			if done[5]{
				return taxa.FileE{}, fmt.Errorf("duplicate field")
			}
			done[5] = true
			fileE.Tags = field.(dataclasses.MetadataStrS)
		case "Size":
			if done[6]{
				return taxa.FileE{}, fmt.Errorf("duplicate field")
			}
			done[6] = true
			fileE.Size = field.(dataclasses.MetadataInt)
		case "Mtime":
			if done[7]{
				return taxa.FileE{}, fmt.Errorf("duplicate field")
			}
			done[7] = true
			fileE.Mtime = field.(dataclasses.MetadataInt)
		case "Missing":
			if done[8]{
				return taxa.FileE{}, fmt.Errorf("duplicate field")
			}
			done[8] = true
			fileE.Missing = field.(dataclasses.MetadataBool)
		default:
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
