package dto

// AddressResponse is normalized ViaCEP data.
type AddressResponse struct {
	CEP          string `json:"cep" example:"01310100"`
	Street       string `json:"street"`
	Neighborhood string `json:"neighborhood"`
	City         string `json:"city"`
	State        string `json:"state" example:"SP"`
}
