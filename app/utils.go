package main

import (
	"fmt"
	"math/rand"
	"strings"
)

func parseRESPStringToArray(input string) ([]string, error) {
	var result []string

	// Split the input string by "\r\n" to separate individual RESP elements.
	elements := strings.Split(input, "\r\n")

	// The first element should be "*<number>", indicating the number of elements in the array.
	if len(elements) < 2 || !strings.HasPrefix(elements[0], "*") {
		return nil, fmt.Errorf("invalid RESP string format")
	}

	// Parse each element starting from the second element.
	for i := 1; i < len(elements); i++ {
		if i%2 == 0 {
			// Odd-indexed elements are keywords, convert them to uppercase.
			result = append(result, elements[i])
		}
	}

	return result, nil
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"

	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func arrayToRESPString(array []string) []byte {
	var result strings.Builder

	// Append the array length.
	result.WriteString(fmt.Sprintf("*%d\r\n", len(array)))

	// Append each element in the array.
	for _, element := range array {
		result.WriteString(fmt.Sprintf("$%d\r\n%s\r\n", len(element), element))
	}

	return []byte(result.String())
}
