package viacep

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var digitsOnly = regexp.MustCompile(`\D`)

var ErrNotFound = errors.New("cep not found")

// Address from ViaCEP.
type Address struct {
	CEP          string `json:"cep"`
	Street       string `json:"street"`
	Neighborhood string `json:"neighborhood"`
	City         string `json:"city"`
	State        string `json:"state"`
}

type viaCEPResponse struct {
	CEP          string `json:"cep"`
	Logradouro   string `json:"logradouro"`
	Bairro       string `json:"bairro"`
	Localidade   string `json:"localidade"`
	UF           string `json:"uf"`
	Erro         string `json:"erro"`
}

// Client calls ViaCEP.
type Client struct {
	HTTP *http.Client
}

// NewClient returns a Client with timeout.
func NewClient() *Client {
	return &Client{HTTP: &http.Client{Timeout: 5 * time.Second}}
}

// NormalizeCEP keeps 8 digits.
func NormalizeCEP(cep string) (string, error) {
	d := digitsOnly.ReplaceAllString(cep, "")
	if len(d) != 8 {
		return "", fmt.Errorf("invalid cep")
	}
	return d, nil
}

// Lookup fetches address for CEP.
func (c *Client) Lookup(cep string) (*Address, error) {
	norm, err := NormalizeCEP(cep)
	if err != nil {
		return nil, err
	}
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", norm)
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var raw viaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	if strings.EqualFold(raw.Erro, "true") || raw.Localidade == "" {
		return nil, ErrNotFound
	}
	return &Address{
		CEP:          norm,
		Street:       raw.Logradouro,
		Neighborhood: raw.Bairro,
		City:         raw.Localidade,
		State:        strings.ToUpper(raw.UF),
	}, nil
}