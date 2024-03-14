package main

// import (
// 	"bufio"
// 	"fmt"
// 	"os"
// 	"regexp"
// 	"strconv"
// 	"strings"
// )

// func replaceHex(input string) string {
// 	re := regexp.MustCompile(`(\b[0-9A-Fa-f]+)\s*\(hex\)`)
// 	return re.ReplaceAllStringFunc(input, func(match string) string {
// 		hexStr := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(match, "("), ")"))
// 		return fmt.Sprintf("%d", hexToDecimal(hexStr))
// 	})
// }

// func hexToDecimal(hexStr string) int64 {
// 	dec, _ := strconv.ParseInt(hexStr, 16, 64)
// 	return dec
// }

// func replaceBin(input string) string {
// 	re := regexp.MustCompile(`(\b[01]+)\s*\(bin\)`)
// 	return re.ReplaceAllStringFunc(input, func(match string) string {
// 		binStr := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(match, "("), ")"))
// 		return fmt.Sprintf("%d", binToDecimal(binStr))
// 	})
// }

// func binToDecimal(binStr string) int64 {
// 	dec, _ := strconv.ParseInt(binStr, 2, 64)
// 	return dec
// }

// func convertUp(input string) string {
// 	re := regexp.MustCompile(`(\b\w+)\s*\(up(?:,\s*(\d+))?\)`)
// 	return re.ReplaceAllStringFunc(input, func(match string) string {
// 		words := strings.Split(match, ",")
// 		if len(words) > 1 {
// 			num, _ := strconv.Atoi(strings.TrimSpace(words[1]))
// 			return strings.ToUpper(strings.Join(strings.Fields(words[0]), " ")[:num]) + strings.Join(strings.Fields(words[0]), " ")[num:]
// 		}
// 		return strings.ToUpper("$1")
// 	})
// }

// func convertLow(input string) string {
// 	re := regexp.MustCompile(`(\b\w+)\s*\(low(?:,\s*(\d+))?\)`)
// 	return re.ReplaceAllStringFunc(input, func(match string) string {
// 		words := strings.Split(match, ",")
// 		if len(words) > 1 {
// 			num, _ := strconv.Atoi(strings.TrimSpace(words[1]))
// 			return strings.ToLower(strings.Join(strings.Fields(words[0]), " ")[:num]) + strings.Join(strings.Fields(words[0]), " ")[num:]
// 		}
// 		return strings.ToLower("$1")
// 	})
// }

// func convertCap(input string) string {
// 	re := regexp.MustCompile(`(\b\w+)\s*\(cap(?:,\s*(\d+))?\)`)
// 	return re.ReplaceAllStringFunc(input, func(match string) string {
// 		words := strings.Split(match, ",")
// 		if len(words) > 1 {
// 			num, _ := strconv.Atoi(strings.TrimSpace(words[1]))
// 			return strings.Title(strings.ToLower(strings.Join(strings.Fields(words[0]), " ")[:num])) + strings.Join(strings.Fields(words[0]), " ")[num:]
// 		}
// 		return strings.Title(strings.ToLower("$1"))
// 	})
// }

// func fixPunctuation(input string) string {
// 	re := regexp.MustCompile(`(?:(?:[.,!?;:]+)(?:\s*[.,!?;:]*)*)+`)
// 	return re.ReplaceAllStringFunc(input, func(match string) string {
// 		if len(match) > 3 {
// 			return string(match[0]) + strings.TrimSpace(match[1:len(match)-1]) + string(match[len(match)-1])
// 		}
// 		return match
// 	})
// }

// func fixA(input string) string {
// 	re := regexp.MustCompile(`\ba\s+([aeiouh])`)
// 	return re.ReplaceAllString(input, "an $1")
// }

// func fixQuotes(input string) string {
// 	re := regexp.MustCompile(`\b'\s*([^']+?)\s*'`)
// 	return re.ReplaceAllString(input, "'$1'")
// }

// func modifyText(inputFile, outputFile string) error {
// 	inputFileHandle, err := os.Open(inputFile)
// 	if err != nil {
// 		return err
// 	}
// 	defer inputFileHandle.Close()

// 	scanner := bufio.NewScanner(inputFileHandle)
// 	var modifiedLines []string

// 	for scanner.Scan() {
// 		line := scanner.Text()

// 		line = replaceHex(line)
// 		line = replaceBin(line)
// 		line = convertUp(line)
// 		line = convertLow(line)
// 		line = convertCap(line)
// 		line = fixPunctuation(line)
// 		line = fixQuotes(line)
// 		line = fixA(line)

// 		modifiedLines = append(modifiedLines, line)
// 	}

// 	if err := scanner.Err(); err != nil {
// 		return err
// 	}

// 	outputFileHandle, err := os.Create(outputFile)
// 	if err != nil {
// 		return err
// 	}
// 	defer outputFileHandle.Close()

// 	writer := bufio.NewWriter(outputFileHandle)
// 	defer writer.Flush()

// 	for _, line := range modifiedLines {
// 		fmt.Fprintln(writer, line)
// 	}

// 	return nil
// }

// func main() {
// 	inputFile := "input.txt"
// 	outputFile := "output.txt"
// 	if err := modifyText(inputFile, outputFile); err != nil {
// 		fmt.Println("Error:", err)
// 		return
// 	}
// 	fmt.Println("Text modified successfully!")
// }
