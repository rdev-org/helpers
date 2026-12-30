package generate

import (
	"crypto/rand"
	"math/big"
)

func GenerateRandomPassword(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*-[{]};:<>?.,/()_=+"
	runes := []rune(charset)
	result := make([]rune, length)

	for i := range length {
		max := big.NewInt(int64(len(runes)))
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return ""
		}
		result[i] = runes[n.Int64()]
	}

	return string(result)
}

func GenerateRandomToken(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	runes := []rune(charset)
	result := make([]rune, length)

	for i := range length {
		max := big.NewInt(int64(len(runes)))
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return ""
		}
		result[i] = runes[n.Int64()]
	}

	return string(result)
}

func GenerateRandomOTP(length int) string {
	const charset = "0123456789"
	runes := []rune(charset)
	result := make([]rune, length)

	for i := range length {
		max := big.NewInt(int64(len(runes)))
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return ""
		}
		result[i] = runes[n.Int64()]
	}

	return string(result)
}
