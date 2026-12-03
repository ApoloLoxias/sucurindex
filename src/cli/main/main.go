package main

import (
	"fmt"

	"github.com/ApoloLoxias/sucurindex/src/coil"
	"github.com/ApoloLoxias/sucurindex/src/dataclasses"
	"github.com/ApoloLoxias/sucurindex/src/dataclasses/taxa"
	"github.com/ApoloLoxias/sucurindex/src/environment"
	"github.com/ApoloLoxias/sucurindex/src/venom"
)

func main() {
	id := dataclasses.ID{1}
	name := dataclasses.MetadataStr{
		Kind:  "Name",
		Value: "Example File",
	}
	desc := dataclasses.MetadataStr{
		Kind:  "Description",
		Value: "This is an example file",
	}
	paths := dataclasses.MetadataStrS{
		Kind:  "Paths",
		Value: []string{"path/to/file", "path/to/name"},
	}
	id1 := dataclasses.NewID()
	id2 := dataclasses.NewID()
	p1 := dataclasses.LinkProperty{
		Name:  "direction",
		Value: "outgoing",
	}
	p2 := dataclasses.LinkProperty{
		Name:  "type",
		Value: "inspired_by",
	}
	props := []dataclasses.LinkProperty{p1, p2}

	l := dataclasses.Link{
		Source:     id1,
		Target:     id2,
		Properties: props,
	}
	links := dataclasses.MetadataLinkS{[]dataclasses.Link{l, l}}
	tags := dataclasses.MetadataStrS{
		Kind:  "Tags",
		Value: []string{"tag1", "tag2"},
	}
	size := dataclasses.MetadataInt{
		Kind:  "Size",
		Value: 1,
	}
	mtime := dataclasses.MetadataInt{
		Kind:  "Mtime",
		Value: 2,
	}
	miss := dataclasses.MetadataBool{
		Kind:  "Missing",
		Value: false,
	}

	file := taxa.FileE{
		ID:          id,
		Name:        name,
		Description: desc,
		Paths:       paths,
		Links:       links,
		Tags:        tags,
		Size:        size,
		Mtime:       mtime,
		Missing:     miss,
	}

	os := dataclasses.MetadataStr{"Os", "TempleOS"}
	hName := dataclasses.MetadataStr{"HostName", "KingTerry"}
	users := dataclasses.MetadataStrS{"Users", []string{"Davis", "theTerrible"}}
	name.Value = "Example laptop"
	desc.Value = "HolyC"

	host := taxa.HostE{
		ID:          id,
		Name:        name,
		Description: desc,
		OS:          os,
		HostName:    hName,
		Users:       users,
	}

	fmt.Println(coil.WriteEpithet(file) + "fin")
	fmt.Println(coil.WriteEpithet(host) + "fin")

	env, err := environment.GetEnv()
	fmt.Println(err)
	fmt.Println(venom.StoreEpithetString(env, coil.WriteEpithet(file), file.ID))

	decodedFile := coil.ParseMdString(coil.WriteEpithet(file))
	fmt.Println("decoded:")
	fmt.Println(decodedFile)
}

/*
import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("    SucI: Slither surreptitiously!")
	scanner := bufio.NewScanner(os.Stdin)
	userInputParser := userInputParserGenerator()

	for {
		fmt.Print("---\n  SucurIndex > ")
		scanner.Scan()
		userInput := scanner.Text()
		commands, been_commanded := getCommands(userInput)
		if been_commanded == false {
			continue
		}

		command, available := userInputParser[commands.main]
		if !available {
			fmt.Println("    SucI: Unavailable command")
			continue
		}
		command.execution(commands.arguments)
	}
}

type Commands struct {
	main      string
	arguments []string
}

type Command struct {
	names       []string
	description string
	execution   func([]string)
}

var availableCommands = []Command{
	{
		names:       []string{"exit", "quit", "q"},
		description: "Exits SucurIndex",
		execution:   cliExit,
	},
	{
		names:       []string{"slither", "index-folder"},
		description: "Slithers through a folder and index its files",
		execution:   cliSLither,
	},
}

func getCommands(userInput string) (commands Commands, command_entered bool) {
	fields := strings.Fields(userInput)
	if len(fields) == 0 {
		return commands, false
	}
	commands.main = fields[0]
	commands.arguments = fields[1:]
	return commands, true
}

func userInputParserGenerator() (parser map[string]Command) {
	parser = map[string]Command{}
	for _, command := range availableCommands {
		for _, name := range command.names {
			parser[name] = command
		}
	}
	return parser
}

func cliExit(args []string) {
	if len(args) != 0 {
		fmt.Println("    SucI: Exit command takes no arguments")
		return
	}
	os.Exit(0)
}

func cliSLither(args []string) {
	if len(args) == 0 {
		fmt.Println(
			"    Suci: Must provide a the path of a directory that is to be " +
				"slithered through",
		)
		return
	}
	if len(args) > 1 {
		fmt.Println("    SucI: Slither command takes a single argument: " +
			"the path to a directory")
		return
	}
	fmt.Printf("    SucI: Slithering through %v\n", args[0])
}
*/
