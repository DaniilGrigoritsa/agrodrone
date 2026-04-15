package otp

import (
	"math/rand/v2"
	"strconv"
	"strings"
)

const defaultCodeLength = 6

func GenerateOTPCode() string {
	return generateOTPCode(defaultCodeLength)
}

func GenerateOTPCodeN(n int) string {
	return generateOTPCode(n)
}

func generateOTPCode(length int) string {
	var code strings.Builder

	code.Grow(length)

	for i := 0; i < length; i++ {
		code.WriteString(strconv.Itoa(rand.IntN(10)))
	}

	return code.String()
}
