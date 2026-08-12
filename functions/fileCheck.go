package functions

import (
	"fmt"
	"os"
	"strings"
)

// FileCheck returns an available output path. If outputFile already exists,
// it asks whether to overwrite it and otherwise prompts for a replacement.
func FileCheck(outputFile string) string {
	_, err := os.Stat(outputFile)
	if err == nil {
		var userChoice string
		fmt.Print("This file already exists, do you wish to overwrite its content? (Y/N): ")
		fmt.Scan(&userChoice)
		userChoice = strings.ToLower(userChoice)

		if userChoice != "y" {
			var newFile string
			fmt.Print("Enter new file name: ")
			fmt.Scan(&newFile)
			_, err := os.Stat(newFile)
			if err != nil {
				outputFile = newFile
			}
		}
	}
	return outputFile
}
