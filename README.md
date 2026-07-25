# Multithreading CEP

Sistema em Go que consulta o endereço de um CEP em duas APIs simultaneamente (BrasilAPI e ViaCEP) e retorna a resposta da API que responder mais rápido, descartando a mais lenta.

## Tecnologias

- Go 1.25.7
- Goroutines, Channels e `select`
- `net/http`

## APIs consumidas

- BrasilAPI: `https://brasilapi.com.br/api/cep/v1/{cep}`
- ViaCEP: `http://viacep.com.br/ws/{cep}/json/`

## Como rodar

Pré-requisito: Go instalado (versão 1.25 ou superior).

```bash
git clone git@github.com:Izabelly-Melo/multithreading.git
cd multithreading
go run cmd/main.go
```

O servidor sobe na porta `8080`.

## Como testar

Com o servidor rodando, faça uma requisição informando um CEP válido (sem hífen ou com hífen):

```bash
curl http://localhost:8080/01310100
```

Resposta esperada (200 OK), com os dados do endereço e a API que respondeu primeiro:

```json
{
  "Cep": "01310-100",
  "Logradouro": "Avenida Paulista",
  "Bairro": "Bela Vista",
  "Cidade": "São Paulo",
  "UF": "SP",
  "API": "BrasilAPI"
}
```

No terminal onde o servidor está rodando, também é exibido qual API respondeu mais rápido:

```
Resposta mais rápida: BrasilAPI | Endereço: &{Cep:01310-100 Logradouro:Avenida Paulista Bairro:Bela Vista Cidade:São Paulo UF:SP API:BrasilAPI}
```

### Testando o timeout

Para simular o cenário de timeout (nenhuma API responde em até 1 segundo), basta descomentar a linha `time.Sleep(...)` dentro das goroutines em `cmd/main.go` e reiniciar o servidor. A resposta esperada é `504 Gateway Timeout` com a mensagem `timeout`.
