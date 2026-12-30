package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

// Hello returns a greeting for the named person.
func Hello(name string) (string, error){
    // If no name was given, return error with a message. 
	if name == ""{
		return name, errors.New("empty name")
	}
	
	// If a name was recieved, return a value that embeds the name
	// in a greeting message. 
    message := fmt.Sprintf(randomFormat(), name)
    return message, nil
}

func randomFormat() string {
	// A slice (array) of message formats. 
	formats := []string{
		"Hi, %v. Welcome!", 
		"Great to see you, %v!", 
		"Greetings, %v! Pleased to meet your acquaintance.", 
	}
	return formats[rand.Intn(len(formats))]
}