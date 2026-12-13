package models

type Payment struct {
	BaseModel
	BookingID string `gorm:"type:varchar(32);not null;index"`

	AmountDollar int64         `gorm:"not null;check:amount_dollar >= 0"`
	Status       PaymentStatus `gorm:"type:varchar(20);not null;default:INITIATED"`

	TransactionReference *string `gorm:"type:varchar(50);uniqueIndex"`

	Booking Booking `gorm:"foreignKey:BookingID"`
}
