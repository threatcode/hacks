package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/ditashi/jsbeautifier-go/jsbeautifier"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)

	for sc.Scan() {
		path := sc.Text()
		options := jsbeautifier.DefaultOptions()
		beautified := jsbeautifier.BeautifyFile(path, options)

		err := os.WriteFile(path, []byte(*beautified), 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error writing file: %s\n", err)
		}
	}
}
