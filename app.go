package goreloaded

import (
	"regexp"
	"strconv"
	"strings"
)

func convertHexToDecimal(input string) string {
	decNUm, error := strconv.ParseInt(input, 16, 64)
	CheckError(error)
	return strconv.Itoa(int(decNUm))
}

func convertBinToDecimal(input string) string {
	// re := regexp.MustCompile(`([01]+)\(bin\)`)
	// matches := re.FindAllStringSubmatch(input, -1)
	// for _, match := range matches {
	// 	hexStr := match[1]
	// 	decimal, err := strconv.ParseInt(hexStr, 2, 64)
	// 	if err != nil {
	// 		return input
	// 	}
	// 	decimalStr := strconv.FormatInt(decimal, 10)
	// 	input = strings.Replace(input, hexStr+"(bin)", decimalStr, 1)
	// }
	return input
}
// func convertBinToDecimal(binary string) (int64, error) {
// 	decimal, err := strconv.ParseInt(binary, 2, 64)
// 	if err != nil {
// 		return 0, err
// 	}
// 	return decimal, nil
// }

func convertLower(input string) string {
	// re := regexp.MustCompile(`([^\s]+)\(low\)`)
	// matches := re.FindAllStringSubmatch(input, -1)
	// for _, match := range matches {
	// 	word := match[1]
	// 	lowerWord := strings.ToUpper(word)
	// 	input = strings.Replace(input, word+"(low)", lowerWord, 1)
	// }
	return strings.ToLower(input)
}

func convertToUpper(input string) string {
	// re := regexp.MustCompile(`([^\s]+)\(up\)`)
	// matches := re.FindAllStringSubmatch(input, -1)
	// for _, match := range matches {
	// 	word := match[1]
	// 	upperWord := strings.ToUpper(word)
	// 	input = strings.Replace(input, word+"(up)", upperWord, 1)
	// }
	// return inputO
	return strings.ToUpper(input)
}

func convertToCap(input string) string {
	input = convertToUpper(input[:1]) + input[1:]
	re := regexp.MustCompile(`([^\s]+)\(cap\)`)
	matches := re.FindAllStringSubmatch(input, -1)
	for _, match := range matches {
		word := match[1]
		capWord := strings.Title(word)
		input = strings.Replace(input, word+"(cap)", capWord, 1)
	}
	return input
}

func convertText(input string) string {
	input = convertUpLowCap(input)
	input = convertUpLowCapNumbered(input)
	return input
}

func convertUpLowCap(input string) string {
	re := regexp.MustCompile(`\b(\w+)\s*\((up|low|cap)\)\b`)
	matches := re.FindAllStringSubmatch(input, -1)
	for _, match := range matches {
		word := match[1]
		command := match[2]
		switch command {
		case "up":
			input = strings.Replace(input, word+"(up)", strings.ToUpper(word), 1)
		case "low":
			input = strings.Replace(input, word+"(low)", strings.ToLower(word), 1)
		case "cap":
			input = strings.Replace(input, word+"(cap)", strings.Title(strings.ToLower(word)), 1)
		}
	}
	return input
}

func convertUpLowCapNumbered(input string) string {
	re := regexp.MustCompile(`\b(\w+)\s*\((up|low|cap),\s*(\d+)\)\b`)
	matches := re.FindAllStringSubmatch(input, -1)
	words := strings.Fields(input)

	for _, match := range matches {
		command := match[2]
		numStr := match[3]
		num, _ := strconv.Atoi(numStr)

		switch command {
		case "low":
			for i := 0; i < num && i < len(words); i++ {
				words[i] = strings.ToLower(words[i])
			}
		case "up":
			for i := 0; i < num && i < len(words); i++ {
				words[i] = strings.ToUpper(words[i])
			}
		case "cap":
			for i := 0; i < num && i < len(words); i++ {
				words[i] = strings.Title(words[i])
			}
		}
	}

	return strings.Join(words, " ")
}


func convertedByNumber(word string, command string, num int) string {
	var convertedWord string
	switch command {
	case "up":
		return strings.ToUpper(word[:num]) + convertedWord[num:]
	case "low":
		return strings.ToLower(word[:num]) + convertedWord[num:]
	case "cap":
		return strings.Title(strings.ToLower(word[:num])) + convertedWord[num:]
	default:
		return convertedWord
	}
}
