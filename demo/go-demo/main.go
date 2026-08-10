package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	fmt.Println("=================================================")
	fmt.Println(" Splsh Go Demo Application")
	fmt.Println("=================================================")
	fmt.Println("Go Version: ", runtime.Version())
	fmt.Println("GOROOT:     ", os.Getenv("GOROOT"))
	fmt.Println("=================================================")
}
