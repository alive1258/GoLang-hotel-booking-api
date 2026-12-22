package service

import (
	"errors"
	"time"

	"hotel-booking-api/internal/dto"
	"hotel-booking-api/internal/models"
	"hotel-booking-api/internal/repository"
)

type RoomService struct {
	rooms  *repository.RoomRepository
	hotels *repository.HotelRepository
}

func NewRoomService(rooms *repository.RoomRepository, hotels *repository.HotelRepository) *RoomService {
	return &RoomService{rooms: rooms, hotels: hotels}
}

var (
	ErrRoomNotFound = errors.New("room not found")
	ErrInvalidDates = errors.New("check_out must be after check_in")
)

func (s *RoomService) Create(hotelID string, req dto.RoomRequest) (*models.Room, error) {
	h, err := s.hotels.FindByID(hotelID)
	if err != nil {
		return nil, err
	}
	if h == nil {
		return nil, ErrHotelNotFound
	}

	room := &models.Room{
		HotelID:       hotelID,
		Name:          req.Name,
		RoomType:      models.RoomType(req.RoomType),
		Description:   req.Description,
		PricePerNight: req.PricePerNight,
		Capacity:      req.Capacity,
		TotalUnits:    req.TotalUnits,
		ImageURL:      req.ImageURL,
	}
	if err := s.rooms.Create(room); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *RoomService) Update(id string, req dto.RoomRequest) (*models.Room, error) {
	room, err := s.rooms.FindByID(id)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}
	room.Name = req.Name
	room.RoomType = models.RoomType(req.RoomType)
	room.Description = req.Description
	room.PricePerNight = req.PricePerNight
	room.Capacity = req.Capacity
	room.TotalUnits = req.TotalUnits
	room.ImageURL = req.ImageURL
	if err := s.rooms.Update(room); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *RoomService) Delete(id string) error {
	room, err := s.rooms.FindByID(id)
	if err != nil {
		return err
	}
	if room == nil {
		return ErrRoomNotFound
	}
	return s.rooms.Delete(id)
}

func (s *RoomService) Get(id string) (*models.Room, error) {
	room, err := s.rooms.FindByID(id)
	if err != nil {
		return nil, err
	}
	if room == nil {
		return nil, ErrRoomNotFound
	}
	return room, nil
}

func (s *RoomService) ListByHotel(hotelID string) ([]models.Room, error) {
	return s.rooms.ListByHotel(hotelID)
}

func (s *RoomService) Search(req dto.RoomSearchQuery) ([]models.Room, error) {
	checkIn, err := time.Parse("2006-01-02", req.CheckIn)
	if err != nil {
		return nil, errors.New("invalid check_in format (YYYY-MM-DD)")
	}
	checkOut, err := time.Parse("2006-01-02", req.CheckOut)
	if err != nil {
		return nil, errors.New("invalid check_out format (YYYY-MM-DD)")
	}
	if !checkOut.After(checkIn) {
		return nil, ErrInvalidDates
	}
	return s.rooms.AvailableRooms(req.HotelID, checkIn, checkOut)
}