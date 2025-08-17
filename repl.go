package main

import (
	"bufio"
	"fmt"
	"strings"
	"os"
)

type clicmd struct{
	name string
	desc string
	callback func() error
}

func startRepl(){
	reader:=bufio.NewScanner(os.Stdin)

	for{
		fmt.Print("Pokedex> ")
		reader.Scan()

		words:= cleanInput(reader.Text())
		if len(words)==0{
			continue
		}
		cmdname:=words[0];
		command,exists:=getCommands()[cmdname]
		if exists{
			err:=command.callback()
			if err!=nil{
				fmt.Println(err)
			}
			continue
		}else{
			fmt.Println("Unknown command")
			continue
		}
	}
}

func getCommands() map[string]clicmd {
	return map[string]clicmd{
		"help":{
			name:"help",
			desc: "Display a help message",
			callback: commandHelp,
		},
		"exit":{
			name:"exit",
			desc:"Exit the Pokedex",
			callback: commandExit,
		},
	}
}


func cleanInput(text string) []string{
	trimmed:=strings.TrimSpace(text)
	lowered:=strings.ToLower(trimmed)
	return strings.Fields(lowered)
}