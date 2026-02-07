package main

import (
	"flag"
	"fmt"
)

func main() {
	var folder string
	var email string
	flag.StringVar(&folder, "add", "", "")
	flag.StringVar(&email, "email", "", "the email to scan")
	flag.Parse()

	if folder != "" {
		scan(folder)
		return
	}

	fmt.Println("folder:", folder)
	fmt.Println("email:", email)

	stats(email)
}
