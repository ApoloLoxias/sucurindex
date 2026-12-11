package environment

import (
	"github.com/BurntSushi/toml"
	"os"
	"fmt"
	"github.com/ApoloLoxias/sucurindex/src/dataclasses"
	"github.com/ApoloLoxias/sucurindex/src/coil"
	"path/filepath"
)

	const EnvPath = "/tmp/sid/env.toml"



func GetEnv() (env dataclasses.Environment, err error) {
	path, _ := filepath.Abs(EnvPath)
	_, err = toml.DecodeFile(path, &env)
	if err != nil {
		return dataclasses.Environment{}, err
	}
	return env, err
}

/* ------------- */

//note that the returned []byte representation of the epithet doesn't contain its id, even if retrieved from id

func RetrieveEpithetFromPath(path string) ([]byte, error){
	return os.ReadFile(path)
}

func RetrieveEpithetFromId(env dataclasses.Environment, id dataclasses.ID) ([]byte, error){
	var found bool = false
	var epithet []byte

	for _, path := range coil.FindStoragePathsFromId(env, id){
		fmt.Println("path", path)
		epithetCandidate, err := RetrieveEpithetFromPath(path)
		if err == nil{
			if found{
				return []byte{}, fmt.Errorf("there's more than one epithet stored with that id")
			}
			found = true
			epithet = epithetCandidate
			fmt.Println("epithet?", epithet != nil)
		}
		fmt.Println("found", found)

	}
	fmt.Println("exited loop. Found?", found)
		fmt.Println("epithet?", epithet != nil)

	if found{
		return epithet, nil
	} else{
		return nil, fmt.Errorf("epithet not found")
	}
}

