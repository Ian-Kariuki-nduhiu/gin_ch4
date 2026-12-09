package restaurant

type Table struct {
	ID       int  `json:"id"`
	Number   int  `json:"number" binding:"required,gt=0"`
	Capacity int  `json:"capacity" binding:"gt=0"`
	Occupied bool `json:"occupied"`
}
