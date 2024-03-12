package main

import (
	goreloaded "go-reloaded"
	"os"
	"strings"
)

func main() {
	// first command line arg
	args := os.Args[1]
	// read the content args amd put save into str
	str := goreloaded.ReadFile(args)
	splitString := goreloaded.Convertstringtoarr(str)
	strings.Join(splitString, " ")
	goreloaded.Process(&splitString)
	goreloaded.CreateFile(splitString)
	// err = os.WriteFile(args[1], text, 0644)
	// check(err)e
	// file, err := os.Create("./sample.txt")
	// fileContent, err := io.WriteString(file, string(text))
	// fmt.Println(fileContent)

	//-- sudo code-----
	/*
		1. read from the inpu the content of the file
		2. take the modified version and put into another file.
	*/
}
