package parse

import (
	"strconv"
	"strings"
)

func ParseAmount(token string) (int64, bool) {
	clean := strings.TrimSpace(strings.ToLower(token))
	if clean == "" {
		return 0, false
	}

	multiplier := int64(1)
	if strings.HasSuffix(clean, "k") {
		multiplier = 1000
		clean = strings.TrimSuffix(clean, "k")
	}

	var digits strings.Builder
	for _, r := range clean {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}

	if digits.Len() == 0 {
		return 0, false
	}

	value, err := strconv.ParseInt(digits.String(), 10, 64)
	if err != nil {
		return 0, false
	}
	return value * multiplier, true
}
