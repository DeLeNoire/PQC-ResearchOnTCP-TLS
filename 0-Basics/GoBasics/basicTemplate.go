// Go compiler will compile the code into an executable file. 
// This is the main package, which is the entry point of the program.
// The main package is required for the compiler to know where to start the execution of the program.
// if it is meant as lib then import "fmt" is not required.
package main

// formatting import for the sake of readability and to avoid unused imports.
import "fmt"

func main() {

	// printing to the console
	// fmt.Println is a function that prints to the console.
	// "Hello, World!" is the message that will be printed to the console.
	fmt.Println("Hello, World!")

	// main takes no arguments and returns nothing.
	// When main returns, the process exits with code 0 (success).
	// To exit with another code, call os.Exit from package "os".
}