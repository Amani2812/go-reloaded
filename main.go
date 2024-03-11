package main

import (
	"os"
	"strconv"
	"strings"
	"regexp"

)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	args := os.Args
	text, err := os.ReadFile(args[1])
	check(err)
	err = os.WriteFile(args[2], text, 0644)
	check(err)
}

func convertHexToDecimal(input string) string {

    re := regexp.MustCompile(`([0-9A-Fa-f]+)\(hex\)`)
    matches := re.FindAllStringSubmatch(input, -1)
    for _, match := range matches {
        hexStr := match[1]
        decimal, err := strconv.ParseInt(hexStr, 16, 64)
        if err != nil {
            return input
        }
        decimalStr := strconv.FormatInt(decimal, 10)
        input = strings.Replace(input, hexStr+"(hex)", decimalStr, 1)
    }
    return input
}

func convertBinToDecimal(input string) string {
    re := regexp.MustCompile(`([01]+)\(bin\)`)
    matches := re.FindAllStringSubmatch(input, -1)
    for _, match := range matches {
        hexStr := match[1]
        decimal, err := strconv.ParseInt(hexStr, 2, 64)
        if err != nil {
            return input
        }
        decimalStr := strconv.FormatInt(decimal, 10)
        input = strings.Replace(input, hexStr+"(bin)", decimalStr, 1)
    }
    return input
}
func convertLower(input string) string {
    re := regexp.MustCompile(`([^\s]+)\(low\)`)
    matches := re.FindAllStringSubmatch(input, -1)
    for _, match := range matches {
        word := match[1]
        lowerWord := strings.ToUpper(word)
        input = strings.Replace(input, word+"(low)", lowerWord, 1)
    }
    return input
}
func convertToUpper(input string) string {
    re := regexp.MustCompile(`([^\s]+)\(up\)`)
    matches := re.FindAllStringSubmatch(input, -1)
    for _, match := range matches {
        word := match[1]
        upperWord := strings.ToUpper(word)
        input = strings.Replace(input, word+"(up)", upperWord, 1)
    }
    return input
}
func convertToCap(input string) string {
	input = convertToUpper(input)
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
			input = strings.Replace(input, word+" (up)", strings.ToUpper(word), 1)
		case "low":
			input = strings.Replace(input, word+" (low)", strings.ToLower(word), 1)
		case "cap":
			input = strings.Replace(input, word+" (cap)", strings.Title(strings.ToLower(word)), 1)
		}
	}
	return input
}

func convertUpLowCapNumbered(input string) string {
	re := regexp.MustCompile(`\b(\w+)\s*\((up|low|cap),\s*(\d+)\)\b`)
	matches := re.FindAllStringSubmatch(input, -1)
	for _, match := range matches {
		word := match[1]
		command := match[2]
		numStr := match[3]
		num, _ := strconv.Atoi(numStr)
	}
	var convertedByNumber(word, command string, num int) string {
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

		var convertWord string
		switch command {
		case "up":
			convertWord = strings.ToUpper(word)
		case "low":
			convertWord = strings.ToLower(word)
		case "cap":
			convertWord = strings.Title(strings.ToLower(word))
		}

		input = strings.Replace(input, word+" ("+command+","+numStr+")",1)
	}
	// return input
}
// func convertByNumber(word, convertedWord, command string, num int) string {
// 	switch command {
// 	case "up":
// 		return strings.ToUpper(word[:num]) + convertedWord[num:]
// 	case "low":
// 		return strings.ToLower(word[:num]) + convertedWord[num:]
// 	case "cap":
// 		return strings.Title(strings.ToLower(word[:num])) + convertedWord[num:]
// 	default:
// 		return convertedWord
// 	}
// }
//  func convertToUpper(input string) string {
//     re := regexp.MustCompile(`([^\s]+)\(up\)`)
//     matches := re.FindAllStringSubmatch(input, -1)
//     for _, match := range matches {
//         word := match[1]
//         upperWord := strings.ToUpper(word)
//         input = strings.Replace(input, word+"(up)", upperWord, 1)
//     }
//     return input
// }
// func convertLower(input string) string {
//     re := regexp.MustCompile(`([^\s]+)\(low\)`)
//     matches := re.FindAllStringSubmatch(input, -1)
//     for _, match := range matches {
//         word := match[1]
//         lowerWord := strings.ToUpper(word)
//         input = strings.Replace(input, word+"(low)", lowerWord, 1)
//     }
//     return input
// }
	// func convertToCap(input string) string {
	// 	input = convertToUpper(input)
	// 	re := regexp.MustCompile(`([^\s]+)\(cap\)`)
	// 	matches := re.FindAllStringSubmatch(input, -1)
	// 	for _, match := range matches {
	// 		word := match[1]
	// 		capWord := strings.Title(word)
	// 		input = strings.Replace(input, word+"(cap)", capWord, 1)
	// 	}
	// 	return input
	// }