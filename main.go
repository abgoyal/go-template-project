// main.go
package main

import "fmt"

// version is set by the build process
var version = "dev"

func main() {
	fmt.Printf("Hello from __PROJECT_NAME__! Version: %s\n", version)
}

