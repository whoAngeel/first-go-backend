package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jbenet/go-base58"
)

type Room struct {
	ID            string     `json:"id"`
	HotelID       string     `json:"hotel_id"`
	Number        number     `json:"number"`
	Type          RoomType   `json:"type"`
	Capacity      int        `json:"capacity"`
	PricePerNight Money      `json:"price_per_night"`
	Description   string     `json:"description"`
	Images        []string   `json:"images"`
	Amenities     []string   `json:"amenities"`
	Status        RoomStatus `json:"status"`
	Bookings      []Booking  `json:"bookings"` // para control de disponibilidad
	CreatedAt     string     `json:"created_at"`
	UpdatedAt     string     `json:"updated_at"`
}

type RoomType string

const (
	RoomTypeSingle RoomType = "single"
	RoomTypeDouble RoomType = "double"
	RoomTypeSuite  RoomType = "suite"
	RoomTypeFamily RoomType = "family"
	RoomTypeDeluxe RoomType = "deluxe"
)

// room status representa el estado de la habitacion
type RoomStatus string

const (
	RoomStatusAvailable    RoomStatus = "available"
	RoomStatusOccupied     RoomStatus = "occupied"
	RoomStatusMaintenance  RoomStatus = "maintenance"
	RoomStatusOutOfService RoomStatus = "out_of_service"
)

// booking reporesenta una reserva
type Booking struct {
	ID       string    `json:"id"`
	CheckIn  time.Time `json:"check_in"`
	CheckOut time.Time `json:"check_out"`
	Status   string    `json:"status"` // confirmed, cancelled, completed
}

// * New ROOM
func NewRoom(hotelID, number string, roomType RoomType, capacity int, pricePerNight Money) (*Room, error) {
	if err := ValidateRoomNumber(number); err != nil {
		return nil, err
	}

	if !ValidateRoomType(roomType) {
		return nil, errors.New("invalid room type")
	}

	if capacity <= 0 {
		return nil, errors.New("room capacity must be greater than 0")
	}

	now := time.Now()

	return &Room{
		ID:            NewId(),
		HotelID:       hotelID,
		Number:        number,
		Type:          roomType,
		Capacity:      capacity,
		PricePerNight: pricePerNight,
		Images:        make([]string, 0),
		Amenities:     make([]string, 0),
		Status:        RoomStatusAvailable,
		Bookings:      make([]Booking, 0),
		CreatedAt:     now.Format(time.RFC3339),
		UpdatedAt:     now.Format(time.RFC3339),
	}, nil
}

func (r *Room) AddBooking(checkIn, checkOut time.Time) (*Booking, error) {
	if !r.IsAvailable(checkIn, checkOut) {
		return nil, errors.New("room is not available for the selected dates")
	}

	booking := Booking{
		ID:       NewId(),
		CheckIn:  checkIn,
		CheckOut: checkOut,
		Status:   "confirmed",
	}

	r.Bookings = append(r.Bookings, booking)
	r.UpdatedAt = time.Now().Format(time.RFC3339)

	return &booking, nil
}

func (r *Room) UpdateStatus(status RoomStatus) {
	r.Status = status
	r.UpdatedAt = time.Now().Format(time.RFC3339)
}

func (r *Room) UpdatePrice(newPrice Money) error {
	if err := newPrice.Validate(); err != nil {
		return err
	}
	r.PricePerNight = newPrice
	r.UpdatedAt = time.Now().Format(time.RFC3339)
	return nil
}

// VALIDACIONES

func (r *Room) IsAvailable(checkIn, checkOut time.Time) bool {
	// Verificar estado de la habitación
	if r.Status != RoomStatusAvailable {
		return false
	}

	// Verificar solapamiento con bookings confirmados
	for _, booking := range r.Bookings {
		if booking.Status == "confirmed" {
			// Hay solapamiento si:
			// checkIn < booking.CheckOut && checkOut > booking.CheckIn
			if checkIn.Before(booking.CheckOut) && checkOut.After(booking.CheckIn) {
				return false
			}
		}
	}

	return true
}

func ValidateRoomNumber(number string) error {
	if len(number) == 0 {
		return errors.New("room number cannot be empty")
	}
	if len(number) > 10 {
		return errors.New("room number cannot be longer than 10 characters")
	}
	return nil
}

func ValidateRoomType(roomType RoomType) bool {
	validateTypes := []RoomType{
		RoomTypeDeluxe, RoomTypeSingle, RoomTypeDouble, RoomTypeFamily, RoomTypeSuite,
	}
	for _, valid := range validateTypes {
		if roomType == valid {
			return true
		}
	}
	return false
}

func NewId() string {
	u := uuid.New()
	return base58.Encode(u[:])
}
