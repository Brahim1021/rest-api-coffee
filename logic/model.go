package logic

type Drink struct{
	ID               int    `json:"id"`
	Name             string `json:"name"`
	Price            int    `json:"price"`
	InStock          bool   `json:"inStock"`
	ContainsCaffeine bool   `json:"containsCaffeine"`
	Volume           int    `json:"volume"`
	Description      string `json:"description"`
}

type DrinkShortResponse struct{
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

type UpdateDrink struct{
	Name *string `json:"id"`
	Price *int `json:"price"`
	InStock *bool `json:"inStock"`
	Description *string `json:"description"`
}