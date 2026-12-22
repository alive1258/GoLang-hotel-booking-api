package dto

type HotelRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=150"`
	Description string `json:"description"`
	City        string `json:"city" validate:"required"`
	Country     string `json:"country" validate:"required"`
	Address     string `json:"address"`
	StarRating  int    `json:"star_rating" validate:"gte=1,lte=5"`
	Amenities   string `json:"amenities"`
	ImageURL    string `json:"image_url"`
}

type HotelQuery struct {
	City     string   `query:"city"`
	Country  string   `query:"country"`
	MinPrice *float64 `query:"min_price"`
	MaxPrice *float64 `query:"max_price"`
	Rating   *float64 `query:"rating"`
	Page     int      `query:"page"`
	Limit    int      `query:"limit"`
}