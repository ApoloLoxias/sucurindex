package dataclasses

import (
	"fmt"
	"strings"
)

type Link struct {
	Source     ID
	Target     ID
	Properties LinkPropertyS
}

type LinkProperty struct {
	Name  string
	Value string
}

type LinkPropertyS []LinkProperty

func (l Link) String() string {
	if len(l.Properties) != 0 {
		return fmt.Sprintf("[[%s]]<!--%s-->", l.Target.String(), l.Properties.String())
	}
	return fmt.Sprintf("[[%s]]", l.Target.String())
}

func (lp LinkPropertyS) String() string {
	var sb strings.Builder
	if len(lp) != 0 {
		for i, property := range lp {
			if i != 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(property.Name + "=" + property.Value + ",")
		}
	}
	return sb.String()
}
