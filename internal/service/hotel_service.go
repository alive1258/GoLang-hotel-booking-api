package service

import (
	"errors"

	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/models"
	"hotel-booking-api/internal/repository"
)

type HotelService struct {
	hotels *repository.HotelRepository
	rooms  *repository.RoomRepository
}

func NewHotelService(hotels *repository.HotelRepository, rooms *repository.RoomRepository) *HotelService {
	return &HotelService{hotels: hotels, rooms: rooms}
}

var ErrHotelNotFound = errors.New("hotel not found")

func (s *HotelService) Create(req dto.HotelRequest) (*models.Hotel, error) {
	h := &models.Hotel{
		Name:        req.Name,
		Description: req.Description,
		City:        req.City,
		Country:     req.Country,
		Address:     req.Address,
		StarRating:  req.StarRating,
		Amenities:   req.Amenities,
		ImageURL:    req.ImageURL,
	}
	if err := s.hotels.Create(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *HotelService) Update(id string, req dto.HotelRequest) (*models.Hotel, error) {
	h, err := s.hotels.FindByID(id)
	if err != nil {
		return nil, err
	}
	if h == nil {
		return nil, ErrHotelNotFound
	}
	h.Name = req.Name
	h.Description = req.Description
	h.City = req.City
	h.Country = req.Country
	h.Address = req.Address
	h.StarRating = req.StarRating
	h.Amenities = req.Amenities
	h.ImageURL = req.ImageURL
	if err := s.hotels.Update(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *HotelService) Delete(id string) error {
	h, err := s.hotels.FindByID(id)
	if err != nil {
		return err
	}
	if h == nil {
		return ErrHotelNotFound
	}
	return s.hotels.Delete(id)
}

func (s *HotelService) Get(id string) (*models.Hotel, error) {
	h, err := s.hotels.FindByID(id)
	if err != nil {
		return nil, err
	}
	if h == nil {
		return nil, ErrHotelNotFound
	}
	return h, nil
}

func (s *HotelService) List(q dto.HotelQuery) ([]models.Hotel, int64, error) {
	return s.hotels.List(repository.HotelFilter{
		City:     q.City,
		Country:  q.Country,
		MinPrice: q.MinPrice,
		MaxPrice: q.MaxPrice,
		Rating:   q.Rating,
		Page:     q.Page,
		Limit:    q.Limit,
	})
}