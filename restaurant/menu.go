package restaurant

type MenuItem struct {
	ID      int     `json:"id"`
	Name    string  `json:"name" binding:"required"`
	Price   float64 `json:"price" binding:"required,gt=0"`
	InStock bool    `json:"in_stock"`
}
