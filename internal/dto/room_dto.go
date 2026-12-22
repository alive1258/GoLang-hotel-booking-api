package dto

type RoomRequest struct {
	Name          string  `json:"name" validate:"required"`
	RoomType      string  `json:"room_type" validate:"required,oneof=single double suite deluxe family"`
	Description   string  `json:"description"`
	PricePerNight float64 `json:"price_per_night" validate:"required,gt=0"`
	Capacity      int     `json:"capacity" validate:"gte=1"`
	TotalUnits    int     `json:"total_units" validate:"gte=1"`
	ImageURL      string  `json:"image_url"`
}

type RoomSearchQuery struct {
	HotelID  string `query:"hotel_id" validate:"required"`
	CheckIn  string `query:"check_in" validate:"required"`
	CheckOut string `query:"check_out" validate:"required"`
}