package model

type Product struct {
	Id         int    `json:"id"`
	Sku        string `json:"sku"`
	Name       string `json:"name"`
	Price      int    `json:"price"`
	Stock      int    `json:"stock"`
	Is_active  bool   `json:"active"`
	Created_at string `json:"created_at"`
}

type Stock struct {
	Id         int    `json:"id"`
	Type       string `json:"type"`
	Qty        int    `json:"qty"`
	Note       string `json:"note"`
	Created_at string `json:"created_at"`
}
