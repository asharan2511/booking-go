package main

import "strings"

func inputValidation(firstName string, lastName string, email string) (bool, bool) {

	return len(firstName) >= 2 && len(lastName) >= 2, strings.Contains(email, "@")

}
