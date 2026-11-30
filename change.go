package main

import "fmt"
import "os"

func checkArgsLength() {
	
	if len(os.Args) == 2 {
		return true
	}
}

func main() {
    if checkArgsLength() {
		return
	}
}