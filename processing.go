package goreloaded

func Processing(s *[]string) {
	for i, word := range *s {
		if word == "(hex)"{
			(*s)[i-1] = convertHexToDecimal((*s)[i-1])
			(*s)[i] = "" // remove (hex) in the modified version
		} else if (*s)[i] == "(bin)" && i > 0 {
			(*s)[i-1] = convertBinToDecimal((*s)[i-1])
			*s = append((*s)[:i], (*s)[i+1:]...) // remove (bin) in the modified version
		} else if word == "(up)"{
			(*s)[i-1] = convertToUpper((*s)[i-1])
			(*s)[i] = "" // remove (up) in the modified version
		} else if word == "(low)"{
			(*s)[i-1] = convertLower((*s)[i-1])
			(*s)[i] = "" // remove (low) in the modified version
		} else if word == "(cap)"{
			(*s)[i-1] = convertToCap((*s)[i-1])
			(*s)[i] = "" // remove (cap) in the modified version
		} else if word == "(low, <number>)"{
			(*s)[i-1] = convertUpLowCapNumbered((*s)[i-1])
			(*s)[i] = "" // remove (hex) in the modified version
		} else if word == "(up, cap)"{
			(*s)[i-1] = convertUpLowCap((*s)[i-1])
			(*s)[i] = "" // remove (hex) in the modified version
		}
	}
}
