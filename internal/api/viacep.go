package api

import (
	"encoding/json"
	"fmt"
	"io"
	"multithreading/internal/dto"
	"multithreading/internal/entity"
	"net/http"
)

func viaCepHandler(cep string) (*entity.CEP, error) {
	url := fmt.Sprintf("http://viacep.com.br/ws/%s/json/", cep)
	req, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer req.Body.Close()

	res, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}

	var data dto.BrasilAPIOutput
	err = json.Unmarshal(res, &data)
	if err != nil {
		return nil, err
	}

	responseCep := entity.NewCEP(data.Cep, data.Street, data.Neighborhood, data.City, data.State)

	return responseCep, nil
}
