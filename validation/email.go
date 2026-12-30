package validation

import "regexp"

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func ValidateEmail(email string) (string, bool) {
	if email == "" {
		return "email must not be empty.", false
	}

	if !emailRegex.MatchString(email) {
		return "invalid email format.", false
	}

	return "", true
}
