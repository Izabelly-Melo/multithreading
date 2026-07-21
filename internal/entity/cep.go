package entity

import "strings"

type CEP struct {
	Cep        string
	Logradouro string
	Bairro     string
	Cidade     string
	UF         string
	API        string
}

func NewCEP(cep, logradouro, bairro, cidade, uf string) *CEP {
	return &CEP{
		Cep:        cepFormatador(cep),
		Logradouro: logradouro,
		Bairro:     bairro,
		Cidade:     cidade,
		UF:         uf,
	}
}

func cepFormatador(cep string) string {
	cep = strings.TrimSpace(cep)
	cep = strings.ReplaceAll(cep, "-", "")

	if len(cep) != 8 {
		return cep
	}

	return cep[:5] + "-" + cep[5:]
}
