package handlers

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxNameLength      = 150
	maxPhoneLength     = 20
	maxDiagnosisLength = 2000
)

const dateLayout = "2006-01-02"

func normalizeCPF(raw string) (string, error) {
	var digits strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}

	cpf := digits.String()
	if cpf == "" {
		return "", errors.New("Informe o CPF do paciente.")
	}
	if len(cpf) != 11 {
		return "", errors.New("CPF inválido: informe exatamente 11 dígitos.")
	}

	return cpf, nil
}

func validateName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", errors.New("Informe o nome completo do paciente.")
	}
	if utf8.RuneCountInString(name) > maxNameLength {
		return "", errors.New("Nome completo excede 150 caracteres.")
	}

	return name, nil
}

func validateBirthDate(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", errors.New("Informe a data de nascimento.")
	}

	birth, err := time.Parse(dateLayout, value)
	if err != nil {
		return "", errors.New("Data de nascimento inválida: use o formato AAAA-MM-DD.")
	}
	if birth.After(time.Now()) {
		return "", errors.New("Data de nascimento não pode estar no futuro.")
	}
	if birth.Year() < 1900 {
		return "", errors.New("Data de nascimento anterior a 1900 não é aceita.")
	}

	return birth.Format(dateLayout), nil
}

func validatePhone(raw string) (string, error) {
	phone := strings.TrimSpace(raw)
	if utf8.RuneCountInString(phone) > maxPhoneLength {
		return "", errors.New("Telefone excede 20 caracteres.")
	}

	return phone, nil
}

func validateDiagnosis(raw string) (string, error) {
	diagnosis := strings.TrimSpace(raw)
	if utf8.RuneCountInString(diagnosis) > maxDiagnosisLength {
		return "", errors.New("Diagnóstico excede 2000 caracteres.")
	}

	return diagnosis, nil
}
