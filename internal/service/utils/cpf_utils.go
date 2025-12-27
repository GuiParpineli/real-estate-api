package utils

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func FormatCpf(cpf *string) (string, error) {
	re := regexp.MustCompile(`\D`)
	cleanedCpf := re.ReplaceAllString(*cpf, "")
	cpf = &cleanedCpf

	if len(*cpf) != 11 {
		return "", fmt.Errorf("CPF inválido: deve conter 11 dígitos")
	}

	if !validateCpfDigits(*cpf) {
		return "", fmt.Errorf("CPF inválido")
	}

	formatted := fmt.Sprintf("%s.%s.%s-%s", (*cpf)[:3], (*cpf)[3:6], (*cpf)[6:9], (*cpf)[9:])
	return formatted, nil
}

func validateCpfDigits(cpf string) bool {
	if cpf == strings.Repeat(cpf[:1], 11) {
		return false
	}

	numbers := make([]int, 11)
	for i := 0; i < 11; i++ {
		n, err := strconv.Atoi(string(cpf[i]))
		if err != nil {
			return false
		}
		numbers[i] = n
	}

	if !verifyCpfDigit(numbers[:9], numbers[9]) {
		return false
	}

	return verifyCpfDigit(numbers[:10], numbers[10])
}

func verifyCpfDigit(numbers []int, verifyingDigit int) bool {
	weight := len(numbers) + 1
	sum := 0

	for i, n := range numbers {
		sum += n * (weight - i)
	}

	remainder := sum % 11
	calculatedDigit := 0
	if remainder > 1 {
		calculatedDigit = 11 - remainder
	}

	return calculatedDigit == verifyingDigit
}
