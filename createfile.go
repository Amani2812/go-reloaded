package goreloaded

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func CreateFile(arr []string) {
	content := strings.Join(arr, " ")
	file, err := os.Create("./sample.txt")
	CheckError(err)
	contentfile, err := io.WriteString(file, content)
	CheckError(err)

	fmt.Println(contentfile)

	defer file.Close()
}
