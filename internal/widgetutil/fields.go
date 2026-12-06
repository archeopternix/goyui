package widgetutil

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	yui "github.com/archeopternix/goyui"
)

// IntegerField edits a signed integer within the inclusive range.
func IntegerField(label string, value yui.Value[int], minimum, maximum int, onChange func(int)) *yui.TextFieldBuilder {
	return yui.TypedTextField(label, value, strconv.Itoa, func(text string) (int, error) {
		number, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil {
			return 0, errors.New("enter a whole number")
		}
		if number < minimum || number > maximum {
			return 0, fmt.Errorf("enter a value from %d to %d", minimum, maximum)
		}
		return number, nil
	}, onChange)
}
