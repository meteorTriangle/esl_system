package layout

import (
	"fmt"
	"reflect"
)


func GetFunctionData(data interface{}, functionID string) (string, error) {
	t := reflect.TypeOf(data)
	v := reflect.ValueOf(data)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if field.Name == functionID {
			return v.Field(i).String(), nil
		}
	}
	return "", fmt.Errorf("function ID '%s' not found in data", functionID)
}

func ColorStringToRGB(colorStr string) ([3]uint8, error) {
	var rgb [3]uint8
	_, err := fmt.Sscanf(colorStr, "#%02x%02x%02x", &rgb[0], &rgb[1], &rgb[2])
	if err != nil {
		return rgb, fmt.Errorf("invalid color format: %s", colorStr)
	}
	return rgb, nil
}