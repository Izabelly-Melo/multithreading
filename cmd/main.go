package main

import (
	"encoding/json"
	"fmt"
	"multithreading/internal/api"
	"multithreading/internal/entity"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{cep}", func(w http.ResponseWriter, r *http.Request) {
		cep := r.PathValue("cep")

		ch1 := make(chan *entity.CEP, 1)
		ch2 := make(chan *entity.CEP, 1)

		go func() {
			//time.Sleep(time.Second * 5)
			body, err := api.BrasilCepHandler(cep)
			if err != nil {
				return
			}
			ch1 <- body
		}()

		go func() {
			//time.Sleep(time.Second * 5)
			body, err := api.ViaCepHandler(cep)
			if err != nil {
				return
			}
			ch2 <- body
		}()

		w.Header().Set("Content-Type", "application/json")

		select {
		case msg1 := <-ch1:
			fmt.Printf("Resposta mais rápida: BrasilAPI | Endereço: %+v\n", msg1)
			json.NewEncoder(w).Encode(msg1)
		case msg2 := <-ch2:
			fmt.Printf("Resposta mais rápida: ViaCEP | Endereço: %+v\n", msg2)
			json.NewEncoder(w).Encode(msg2)
		case <-time.After(time.Second * 1):
			fmt.Printf("Erro: timeout\n")
			http.Error(w, "timeout", http.StatusGatewayTimeout)
		}
	})

	http.ListenAndServe(":8080", mux)
}
