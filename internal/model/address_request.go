package model

type PropertyAddressRequest struct {
	Street     string `json:"street"`
	Number     string `json:"number"`
	City       string `json:"city"`
	State      string `json:"state"`
	ZipCode    string `json:"zipCode"`
	PropertyID uint   `json:"propertyId"`
}
