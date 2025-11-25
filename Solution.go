package main

import (
    "fmt"
    "github.com/shritej1808/project/file2"
)

// Exported variable
var ExportedVariable = "Hello, World!"

func main() {
    // Access exported variable inside same file
    fmt.Println(ExportedVariable)

    // Access exported variable from file2 package
    fmt.Println(file2.AnotherExportedVariable)
}
