package goreloaded

import "os"

func ReadFile(text string) string {
	data, err := os.ReadFile(text)
	CheckError(err)

	return string(data)

}
