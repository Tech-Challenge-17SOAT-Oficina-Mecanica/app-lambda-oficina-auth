package domain

import (
	"errors"
	"fmt"
	"testing"
)

func TestNovoCPFAceitaNumeroComOuSemMascara(t *testing.T) {
	for _, valor := range []string{"12345678909", "123.456.789-09", " 123 456 789 09 ", "39053344705"} {
		cpf, err := NovoCPF(valor)
		if err != nil {
			t.Fatalf("%q deveria ser valido: %v", valor, err)
		}
		if len(cpf.Digitos()) != 11 {
			t.Fatalf("%q normalizado para %q", valor, cpf.Digitos())
		}
	}
}

func TestNovoCPFRecusaNumeroInvalido(t *testing.T) {
	invalidos := map[string]string{
		"vazio":                  "",
		"letras":                 "abc",
		"dez digitos":            "1234567890",
		"doze digitos":           "123456789090",
		"cnpj":                   "11.222.333/0001-81",
		"repetido":               "111.111.111-11",
		"primeiro digito errado": "12345678919",
		"segundo digito errado":  "12345678908",
	}
	for nome, valor := range invalidos {
		t.Run(nome, func(t *testing.T) {
			if _, err := NovoCPF(valor); !errors.Is(err, ErrCPFInvalido) {
				t.Fatalf("%q deveria ser recusado, recebeu %v", valor, err)
			}
		})
	}
}

func TestCPFNaoApareceCompletoEmLog(t *testing.T) {
	cpf, err := NovoCPF("12345678909")
	if err != nil {
		t.Fatal(err)
	}
	if texto := fmt.Sprint(cpf); texto != "***.***.***-09" {
		t.Fatalf("mascara inesperada: %s", texto)
	}
	if texto := (CPF{}).String(); texto != "***" {
		t.Fatalf("cpf vazio: %s", texto)
	}
}
