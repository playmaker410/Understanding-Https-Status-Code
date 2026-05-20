package main

import "fmt"

func StatusCategory(statusCode int) string {
	Categories := []string{
		"Informational",
		"Success",
		"Redirecting",
		"Client Error",
		"Server Error",
	}

	index := (statusCode / 100) - 1

	return Categories[index]
}

func main() {
	fmt.Println(StatusCategory(470))
}
