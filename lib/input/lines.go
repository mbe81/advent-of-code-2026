package input

import (
	"log"
	"os"
)

func ReadLine(filename string) string {
	data, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}
	return string(data)
}
