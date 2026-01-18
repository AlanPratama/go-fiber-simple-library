package conv

import "strconv"

func StringToUint(value string) uint {
	parsedValue, err := strconv.ParseUint(value, 10, 64)

	if err != nil {
		return 0
	}

	return uint(parsedValue)
}
