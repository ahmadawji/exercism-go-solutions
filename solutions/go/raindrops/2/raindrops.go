
package raindrops

import (
	"strconv"
	"strings"
)

func Convert(number int) string {
	var result strings.Builder;
	
	sounds := []struct{
		factor int
		sound string
	}{
		{3, "Pling"},
		{5, "Plang"},
		{7, "Plong"},
	}
	for _, s := range sounds{
		if number%s.factor == 0 {
			result.WriteString(s.sound)
		}
	}
	if result.Len() == 0 {
		return strconv.Itoa(number)
	}

	return result.String()
}
