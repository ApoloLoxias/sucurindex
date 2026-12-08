package dataclasses

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

type MetadataS struct {
	Kind  string
	Value []string
}

type MetadataV interface {
	MetadataS() MetadataS
}

type MetadataStr struct {
	Kind  string
	Value string
}

func (md MetadataS) MetadataStr() (MetadataStr, error) {
	if len(md.Value) != 1 {
		return MetadataStr{}, fmt.Errorf("len(md.Value) != 1")
	}
	return MetadataStr{
		Kind:  md.Kind,
		Value: md.Value[0],
	}, nil
}

func (md MetadataStr) MetadataS() MetadataS {
	return MetadataS{Kind: md.Kind, Value: []string{md.Value}}
}

type MetadataInt struct {
	Kind  string
	Value int
}

func (md MetadataS) MetadataInt() (MetadataInt, error) {
	if len(md.Value) != 1 {
		return MetadataInt{}, fmt.Errorf("len(md.Value) != 1")
	}
	val, err := strconv.Atoi(md.Value[0])
	if err != nil {
		return MetadataInt{}, err
	}
	return MetadataInt{Kind: md.Kind, Value: val}, nil
}

func (md MetadataInt) MetadataS() MetadataS {
	return MetadataS{Kind: md.Kind, Value: []string{fmt.Sprintf("%d", md.Value)}}
}

type MetadataBool struct {
	Kind  string
	Value bool
}

func (md MetadataS) MetadataBool() (MetadataBool, error) {
	var mdBool MetadataBool
	mdBool.Kind = md.Kind
	if len(md.Value) != 1 {
		return mdBool, fmt.Errorf("len(Value) != 1")
	}
	if md.Value[0] == "true" {
		mdBool.Value = true
		return mdBool, nil
	}
	if md.Value[0] == "false" {
		mdBool.Value = false
		return mdBool, nil
	}
	return mdBool, fmt.Errorf("Value not a bool")
}

func (md MetadataBool) MetadataS() MetadataS {
	return MetadataS{Kind: md.Kind, Value: []string{fmt.Sprintf("%t", md.Value)}}
}

type MetadataStrS struct {
	Kind  string
	Value []string
}

func (md MetadataS) MetadataStrS() (MetadataStrS, error) {
	mdStrS := MetadataStrS{Kind: md.Kind, Value: md.Value}
	return mdStrS, nil
}

func (md MetadataStrS) MetadataS() MetadataS {
	return MetadataS{Kind: md.Kind, Value: md.Value}
}

type ID uuid.UUID

func (md MetadataS) ID() (ID, error) {
	var id ID
	if len(md.Value) != 1 {
		return id, nil
	}
	idValue, err := uuid.Parse(md.Value[0])
	id = ID(idValue)
	return id, err
}

func (id ID) String() string {
	return uuid.UUID(id).String()
}

func (id ID) MetadataS() MetadataS {
	return MetadataS{Kind: "ID", Value: []string{id.String()}}
}

func NewID() ID {
	return ID(uuid.New())
}

type MetadataLinkS struct {
	Value []Link
}

func (md MetadataS) MetadataLinkS() (MetadataLinkS, error) {
	var mdLinkS MetadataLinkS
	for _, str := range md.Value {
		var link Link
		var properties = LinkPropertyS{}
		str, ok := strings.CutPrefix(str, "[[")
		if !ok {
			return mdLinkS, fmt.Errorf("not a link")
		}
		before, after, ok := strings.Cut(str, "]]")
		if !ok {
			return mdLinkS, fmt.Errorf("not a link")
		}
		targetID, err := uuid.Parse(before)
		if err != nil {
			return mdLinkS, err
		}
		idTarget := ID(targetID)
		link.Target = idTarget
		var property LinkProperty
		strSeq := strings.SplitSeq(after, ",")
		for str = range strSeq {
			str = strings.TrimSpace(str)
			name, value, ok := strings.Cut(str, "=")
			if !ok {
				return mdLinkS, fmt.Errorf("not a link")
			}
			property.Name = name
			property.Value = value
			properties = append(properties, property)
		}
		link.Properties = properties
		mdLinkS.Value = append(mdLinkS.Value, link)
	}
	return mdLinkS, nil
}

func (md MetadataLinkS) MetadataS() MetadataS {
	Kind := "Links"
	strs := []string{}
	links := md.Value

	if len(links) != 0 {
		for _, link := range links {
			strs = append(strs, link.String())
		}

	}
	return MetadataS{Kind: Kind, Value: strs}
}
