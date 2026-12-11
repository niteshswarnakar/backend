package models

type MockUser struct {
	BaseModel
	DisplayName string `gorm:"type:varchar(100);not null"`

	Bookings []Booking `gorm:"foreignKey:UserID"`
}
