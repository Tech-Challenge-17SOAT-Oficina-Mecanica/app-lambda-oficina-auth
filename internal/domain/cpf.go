// Package domain contém as regras de negócio da autenticação, sem depender da AWS.
package domain

import (
	"errors"
	"strings"
)

// ErrCPFInvalido indica um CPF ausente, incompleto ou com dígito verificador errado.
var ErrCPFInvalido = errors.New("cpf invalido")

// CPF guarda somente os 11 dígitos, o mesmo formato de cliente.documento no banco.
type CPF struct{ digitos string }

// NovoCPF aceita o número com ou sem máscara. As regras são as mesmas da API da oficina.
func NovoCPF(valor string) (CPF, error) {
	digitos := somenteDigitos(valor)
	if len(digitos) != 11 || strings.Count(digitos, digitos[:1]) == 11 {
		return CPF{}, ErrCPFInvalido
	}
	if digitoVerificador(digitos, 9) != digitos[9] || digitoVerificador(digitos, 10) != digitos[10] {
		return CPF{}, ErrCPFInvalido
	}
	return CPF{digitos: digitos}, nil
}

// Digitos devolve o CPF completo, para a consulta ao banco. Nunca registrar em log.
func (cpf CPF) Digitos() string { return cpf.digitos }

// String devolve o CPF mascarado, para que um log acidental não exponha o número.
func (cpf CPF) String() string {
	if len(cpf.digitos) != 11 {
		return "***"
	}
	return "***.***.***-" + cpf.digitos[9:]
}

func somenteDigitos(valor string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, valor)
}

func digitoVerificador(digitos string, posicao int) byte {
	soma := 0
	for i := range posicao {
		soma += int(digitos[i]-'0') * (posicao + 1 - i)
	}
	return byte('0' + soma*10%11%10)
}
