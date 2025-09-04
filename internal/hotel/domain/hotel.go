package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jbenet/go-base58"
)

type Hotel struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Address    Address    `json:"address"`
	Descripton string     `json:"description"`
	Stars      StarRating `json:"stars"`
	Amenities  []string   `json:"amenities"`
	Images     []string   `json:"images"`
	Rooms      []Room     `json:"rooms"`
	CreatedAt  string     `json:"created_at"`
	UpdatedAt  string     `json:"updated_at"`
}

type StarRating int

const (
	OneStar StarRating = iota + 1
	TwoStars
	ThreeStars
	FourStars
	FiveStars
)

func (s StarRating) IsValid() bool {
	return s >= OneStar && s <= FiveStars
}

func NewHotel(name, description string, address Address, stars StarRating) (*Hotel, error) {
	if err := ValidateHotelName(name); err != nil {
		return nil, err
	}
	if !stars.IsValid(){
		return nil, errors.New("invalid star rating: must be between 1 and 5")
	}
	if err := address.Validate(); err != nil{
		return nil, err
	}
	now:= time.Now()

	return &Hotel{
		ID: NewHotelID(),
		Name: name,
		Address: address,
		Descripton: description,
		Stars: stars,
		Amenities: make([]string, 0),
		Images: make([]string, 0),
		Rooms: make([]Room, 0),
		CreatedAt: now.Format(time.RFC3339),
		UpdatedAt: now.Format(time.RFC3339),

	}, nil
}

/// agrega una habitacion al hotel
func (h *Hotel) AddRoom(room Room) error{
	// validar que no existan habitaciones con el mismo numero
	
}

func ValidateHotelName(name string) error {
	if len(name) < 2 {
		return errors.New('hotel name must be at least 2 characters long')
	}
	if len(name) > 100 {
		return errors.New('hotel name must be at most 100 characters long')
	}
	return nil
}

func NewHotelID()string {
	u := uuid.New()
	return base58.Encode(u[:])
}