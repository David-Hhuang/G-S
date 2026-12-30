package main

import (
	"fmt"
	"log"

	"example.com/greetings"
)

func main(){ 
	// Set properties of predefined Logger, including 
	// the log entry prefix & a flag to disable printing
	// the time, source file, and line number
	log.SetPrefix("greetings: ")
	log.SetFlags(0)

	// if an error was returned, print to console 
	// & exit the prorgram
	message, err := greetings.Hello("VAMIS-V0") //AMVI- visually augmented-machine intelligence software
	if err != nil {
		log.Fatal(err)
	}

	// If no error was returned, print returned message
	// to the console. 
	fmt.Println(message)
}