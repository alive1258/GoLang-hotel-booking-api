package database

import (
	"log"

	"hotel-booking-api/internal/models"
	"hotel-booking-api/internal/utils"

	"gorm.io/gorm"
)

// Seed inserts a default admin, sample hotels, and rooms on first run.
func Seed(db *gorm.DB) {
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count > 0 {
		return // already seeded
	}

	// Admin
	adminHash, _ := utils.HashPassword("admin123")
	admin := models.User{
		Name:     "Admin",
		Email:    "admin@hotel.local",
		Password: adminHash,
		Role:     models.RoleAdmin,
	}
	db.Create(&admin)

	// Guest
	guestHash, _ := utils.HashPassword("guest123")
	guest := models.User{
		Name:     "John Guest",
		Email:    "guest@hotel.local",
		Password: guestHash,
		Role:     models.RoleGuest,
	}
	db.Create(&guest)

	// Hotels
	hotels := []models.Hotel{
		{
			Name:        "Grand Plaza Hotel",
			Description: "A luxurious 5-star hotel in the heart of the city.",
			City:        "New York",
			Country:     "USA",
			Address:     "123 5th Avenue, New York",
			StarRating:  5,
			Amenities:   "wifi,pool,gym,spa,restaurant,parking",
			ImageURL:    "https://images.unsplash.com/photo-1566073771259-6a8506099945",
		},
		{
			Name:        "Ocean Breeze Resort",
			Description: "Relaxing beachfront resort with stunning ocean views.",
			City:        "Miami",
			Country:     "USA",
			Address:     "456 Ocean Drive, Miami",
			StarRating:  4,
			Amenities:   "wifi,pool,beach,bar,restaurant",
			ImageURL:    "https://images.unsplash.com/photo-1520250497591-112f2f40a3f4",
		},
		{
			Name:        "Mountain View Lodge",
			Description: "Cozy mountain lodge with breathtaking valley views.",
			City:        "Denver",
			Country:     "USA",
			Address:     "789 Mountain Road, Denver",
			StarRating:  3,
			Amenities:   "wifi,fireplace,breakfast,parking",
			ImageURL:    "https://images.unsplash.com/photo-1571896349842-33c89424de2d",
		},
	}
	for i := range hotels {
		db.Create(&hotels[i])
	}

	// Rooms
	rooms := []models.Room{
		{HotelID: hotels[0].ID, Name: "Standard Queen", RoomType: models.RoomDouble, PricePerNight: 150, Capacity: 2, TotalUnits: 10, Description: "Comfortable room with city view."},
		{HotelID: hotels[0].ID, Name: "Executive Suite", RoomType: models.RoomSuite, PricePerNight: 350, Capacity: 4, TotalUnits: 5, Description: "Spacious suite with living area."},
		{HotelID: hotels[1].ID, Name: "Ocean View Room", RoomType: models.RoomDouble, PricePerNight: 200, Capacity: 2, TotalUnits: 15, Description: "Room with direct ocean view."},
		{HotelID: hotels[1].ID, Name: "Beachfront Villa", RoomType: models.RoomDeluxe, PricePerNight: 450, Capacity: 6, TotalUnits: 3, Description: "Private villa steps from the beach."},
		{HotelID: hotels[2].ID, Name: "Cozy Cabin", RoomType: models.RoomSingle, PricePerNight: 120, Capacity: 2, TotalUnits: 8, Description: "Warm cabin with mountain view."},
		{HotelID: hotels[2].ID, Name: "Family Lodge", RoomType: models.RoomFamily, PricePerNight: 280, Capacity: 5, TotalUnits: 4, Description: "Large lodge perfect for families."},
	}
	for i := range rooms {
		db.Create(&rooms[i])
	}

	log.Println("✅ Database seeded with sample data")
	log.Println("   Admin login: admin@hotel.local / admin123")
	log.Println("   Guest login: guest@hotel.local / guest123")
}