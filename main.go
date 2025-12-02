package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	var path string

	args := os.Args


	switch len(args){
		case 1:
			fmt.Fprintln(os.Stderr, "No arguments with path")
			os.Exit(1)
		case 2:
			path = args[1]
		default:
			fmt.Fprintln(os.Stderr, "Too many arguments")
			os.Exit(1)
	}

	file, err := os.Open(path)

	if err != nil {
		fmt.Fprintln(os.Stderr,"Cannot open file: ",err)
		os.Exit(1)
	}

	defer file.Close()

	data := make([]byte, 64)
	
	var lines int
	var hasData bool
	var lastByte byte

	for {
		n, err := file.Read(data)
		
		if n > 0 {
			hasData = true
			for _, s := range data[:n]{
				if s == '\n' {
					lines++
				}
				lastByte = s
			}
		}
		if err != nil {
			if err == io.EOF{
				if hasData && lastByte != '\n'{
					lines++
				}
				
				break
			}
			fmt.Fprintln(os.Stderr, "Error with reading file", err)
			os.Exit(1)
		}
	}

	fmt.Println(lines)
}
