package utils

import (
	"log"
	"os"
)

func Inputs(input string) string {
	content, err := os.ReadFile("inputs/" + input)
	if err != nil {
		log.Fatalf("failed to read file: %v", err)
	}
	return string(content)
}
