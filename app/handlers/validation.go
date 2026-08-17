package handlers

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// Limites alinhados com o schema da tabela `patients`. Validar aqui evita que o
// banco rejeite o dado com uma mensagem técnica que o usuário não entenderia.
const (
	maxNameLength      = 150  // full_name VARCHAR(150)
	maxPhoneLength     = 20   // phone VARCHAR(20)
	maxDiagnosisLength = 2000 // diagnosis é TEXT; o teto é nosso, contra abuso
)

// O layout de data enviado pelo <input type="date"> do formulário.
const dateLayout = "2006-01-02"

// As restrições do HTML (required, pattern, maxlength) valem apenas no
// navegador: qualquer requisição feita fora dele as ignora. Por isso todo campo
// é revalidado aqui antes de chegar ao banco.

// normalizeCPF descarta a máscara e exige exatamente 11 dígitos. Normalizar em
// todos os handlers mantém o formato gravado igual ao formato buscado — sem
// isso, um CPF salvo como "12345678901" nunca seria achado por "123.456.789-01".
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

// validateName exige um nome não vazio dentro do limite da coluna.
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

// validateBirthDate exige uma data real, não futura e não anterior a 1900.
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

// validatePhone aceita telefone vazio: a coluna permite NULL.
func validatePhone(raw string) (string, error) {
	phone := strings.TrimSpace(raw)
	if utf8.RuneCountInString(phone) > maxPhoneLength {
		return "", errors.New("Telefone excede 20 caracteres.")
	}

	return phone, nil
}

// validateDiagnosis aceita diagnóstico vazio: a coluna permite NULL.
func validateDiagnosis(raw string) (string, error) {
	diagnosis := strings.TrimSpace(raw)
	if utf8.RuneCountInString(diagnosis) > maxDiagnosisLength {
		return "", errors.New("Diagnóstico excede 2000 caracteres.")
	}

	return diagnosis, nil
}
