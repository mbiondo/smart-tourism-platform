package domain

import (
	"time"
	"github.com/google/uuid"
)

type Booking struct {
	ID        uuid.UUID     `json:"id"`
	TenantID  uuid.UUID     `json:"tenantId"`
	UserID    uuid.UUID     `json:"userId"`
	AssetID   string        `json:"assetId"` // Ref to TouristAttraction
	Status    BookingStatus `json:"status"`
	
	CheckIn   time.Time `json:"checkIn"`
	CheckOut  time.Time `json:"checkOut"`
	Quantity  int       `json:"quantity"`
	
	TotalPrice int64    `json:"totalPrice"` // Cents
	Currency   string   `json:"currency"`
	
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type BookingStatus string

const (
	BookingRequested      BookingStatus = "requested"
	BookingPendingPayment BookingStatus = "pending_payment"
	BookingConfirmed      BookingStatus = "confirmed"
	BookingCancelled      BookingStatus = "cancelled"
	BookingCompleted      BookingStatus = "completed"
)

type Availability struct {
	AssetID   string    `json:"assetId"`
	Date      time.Time `json:"date"`
	Remaining int       `json:"remaining"`
}
