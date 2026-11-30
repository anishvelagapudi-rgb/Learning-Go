package main

import "fmt"
import "os"

func main() {
    fmt.Println("Hello, World!")
	argsWithProg := os.Args
	fmt.Println(argsWithProg)

	argsWithoutProg := os.Args[1:]
	fmt.Println(argsWithoutProg)

	fmt.Printf("Type: %T\n", os.Args)

}
