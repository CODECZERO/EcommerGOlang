//it consistent a request json validator

package product

type CreateProductRequest struct {
	IteamName      string `json:"iteam_name"`
	PriceInCenters int32 `json:"price_in_centers"`
	Quantity       int32  `json:"quantity"`
}
