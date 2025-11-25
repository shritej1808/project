package main

import (
    "fmt"
    "github.com/yourusername/project/file2"
)

// Exported variable
var ExportedVariable = "Hello, World!"

func main() {
    // Accessing exported identifier in the same file
    fmt.Println(ExportedVariable)

    // Accessing exported identifier from file2 package
    fmt.Println(file2.AnotherExportedVariable)
}
