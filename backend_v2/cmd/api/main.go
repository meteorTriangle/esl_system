package main

// test the layout file loading
import (
	"fmt"
	"testing"

	"esl_backend/internal/repository/file"
	"esl_backend/internal/service/layout"
)

func TestGetAllLayouts(t *testing.T) {
	layouts, err := file.GetAllLayouts()
	if err != nil {
		fmt.Printf("Error loading layouts: %v\n", err)
	}
	fmt.Printf("Loaded %d layouts:\n", len(layouts))
	for _, layout := range layouts {
		fmt.Printf("- ID: %s, Name: %s, Config: %+v\n", layout.ID, layout.Name, layout.LayoutConfig)
	}

}

type FunctionDataTest struct {
	text string	
	color string
}

func main() {
	var FunctionDataTestValue FunctionDataTest
	FunctionDataTestValue.text = "Hello, World!"
	FunctionDataTestValue.color = "red"
	loadData, err := layout.GetFunctionData(FunctionDataTestValue, "text")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Loaded data: %s\n", loadData)
	}
	TestGetAllLayouts(nil)
}