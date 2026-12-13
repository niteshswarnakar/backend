package repo

import (
	"errors"
	"time"

	"github.com/niteshswarnakar/ticket_booking_system/internal/models"
	"gorm.io/gorm"
)

var (
	ErrSeatsUnavailable    = errors.New("one or more seats are no longer available")
	ErrBookingStateChanged = errors.New("booking state changed concurrently")
)

type IBookingRepo interface {
	GetSeatsByIDs(ids []string) ([]models.EventSeat, error)
	GetBookingByUserAndIdempotencyKey(userID, key string) (*models.Booking, error)
	CreateBooking(booking *models.Booking, seats []models.BookingSeat) error
	CreateBookingSeatAndUpdateEventSeat(bookingID string, seat models.BookingSeat) error
	RemoveSeatFromBooking(bookingID, seatID string) error
	GetBookingByID(id string) (*models.Booking, error)
	CompletePayment(bookingID string, payment *models.Payment, seatIDs []string, success bool) error
	ExpireBooking(bookingID string, seatIDs []string) error
	FindExpiredPendingBookings(now time.Time, limit int) ([]models.Booking, error)
}

type bookingRepo struct {
	DB *gorm.DB
}

func NewBookingRepo(db *gorm.DB) IBookingRepo {
	return &bookingRepo{DB: db}
}

func (r *bookingRepo) GetSeatsByIDs(ids []string) ([]models.EventSeat, error) {
	var seats []models.EventSeat
	err := r.DB.Where("id IN ?", ids).Find(&seats).Error
	if err != nil {
		return nil, err
	}
	return seats, nil
}

func (r *bookingRepo) GetBookingByUserAndIdempotencyKey(userID, key string) (*models.Booking, error) {
	var booking models.Booking
	err := preloadBooking(r.DB).
		Where("user_id = ? AND idempotency_key = ?", userID, key).
		First(&booking).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *bookingRepo) CreateBooking(booking *models.Booking, seats []models.BookingSeat) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(booking).Error; err != nil {
			return err
		}

		seatIDs := make([]string, 0, len(seats))
		for i := range seats {
			seats[i].BookingID = booking.ID
			seatIDs = append(seatIDs, seats[i].EventSeatID)
		}
		if err := tx.Create(&seats).Error; err != nil {
			return err
		}

		res := tx.Model(&models.EventSeat{}).
			Where("id IN ? AND status = ?", seatIDs, models.Seat_AVAILABLE).
			Updates(map[string]any{
				"status":             models.Seat_RESERVED,
				"current_booking_id": booking.ID,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != int64(len(seatIDs)) {
			return ErrSeatsUnavailable
		}
		return nil
	})
}

func (r *bookingRepo) GetBookingByID(id string) (*models.Booking, error) {
	var booking models.Booking
	err := preloadBooking(r.DB).
		Where("id = ?", id).
		First(&booking).Error
	if err != nil {
		return nil, err
	}
	return &booking, nil
}

func (r *bookingRepo) CompletePayment(bookingID string, payment *models.Payment, seatIDs []string, success bool) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		bookingStatus := models.Booking_FAILED
		seatUpdates := map[string]any{
			"status":             models.Seat_AVAILABLE,
			"current_booking_id": nil,
		}
		if success {
			bookingStatus = models.Booking_CONFIRMED
			seatUpdates = map[string]any{"status": models.Seat_SOLD}
		}

		res := tx.Model(&models.Booking{}).
			Where("id = ? AND status = ?", bookingID, models.Booking_PENDING_PAYMENT).
			Update("status", bookingStatus)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrBookingStateChanged
		}

		res = tx.Model(&models.EventSeat{}).
			Where("id IN ? AND status = ?", seatIDs, models.Seat_RESERVED).
			Updates(seatUpdates)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != int64(len(seatIDs)) {
			return ErrBookingStateChanged
		}

		if err := tx.Create(payment).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *bookingRepo) CreateBookingSeatAndUpdateEventSeat(bookingID string, seat models.BookingSeat) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		seat.BookingID = bookingID
		if err := tx.Create(&seat).Error; err != nil {
			return err
		}

		res := tx.Model(&models.EventSeat{}).
			Where("id = ? AND status = ?", seat.EventSeatID, models.Seat_AVAILABLE).
			Updates(map[string]any{
				"status":             models.Seat_RESERVED,
				"current_booking_id": bookingID,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrSeatsUnavailable
		}

		res = tx.Model(&models.Booking{}).
			Where("id = ? AND status = ?", bookingID, models.Booking_PENDING_PAYMENT).
			Update("total_amount_dollar", gorm.Expr("total_amount_dollar + ?", seat.UnitPriceDollar))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrBookingStateChanged
		}
		return nil
	})
}

func (r *bookingRepo) RemoveSeatFromBooking(bookingID, seatID string) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		var snapshot models.BookingSeat
		if err := tx.Where("booking_id = ? AND event_seat_id = ?", bookingID, seatID).
			First(&snapshot).Error; err != nil {
			return err
		}

		res := tx.Where("booking_id = ? AND event_seat_id = ?", bookingID, seatID).
			Delete(&models.BookingSeat{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}

		res = tx.Model(&models.EventSeat{}).
			Where("id = ? AND status = ? AND current_booking_id = ?", seatID, models.Seat_RESERVED, bookingID).
			Updates(map[string]any{
				"status":             models.Seat_AVAILABLE,
				"current_booking_id": nil,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrBookingStateChanged
		}

		var remaining int64
		if err := tx.Model(&models.BookingSeat{}).
			Where("booking_id = ?", bookingID).Count(&remaining).Error; err != nil {
			return err
		}

		if remaining == 0 {
			res = tx.Where("id = ? AND status = ?", bookingID, models.Booking_PENDING_PAYMENT).
				Delete(&models.Booking{})
		} else {
			res = tx.Model(&models.Booking{}).
				Where("id = ? AND status = ?", bookingID, models.Booking_PENDING_PAYMENT).
				Update("total_amount_dollar", gorm.Expr("total_amount_dollar - ?", snapshot.UnitPriceDollar))
		}
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrBookingStateChanged
		}
		return nil
	})
}

func (r *bookingRepo) ExpireBooking(bookingID string, seatIDs []string) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Booking{}).
			Where("id = ? AND status = ?", bookingID, models.Booking_PENDING_PAYMENT).
			Update("updated_at", gorm.Expr("updated_at"))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrBookingStateChanged
		}

		if len(seatIDs) > 0 {
			res := tx.Model(&models.EventSeat{}).
				Where("id IN ? AND status = ? AND current_booking_id = ?", seatIDs, models.Seat_RESERVED, bookingID).
				Updates(map[string]any{
					"status":             models.Seat_AVAILABLE,
					"current_booking_id": nil,
				})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != int64(len(seatIDs)) {
				return ErrBookingStateChanged
			}
		}

		if err := tx.Where("booking_id = ?", bookingID).Delete(&models.BookingSeat{}).Error; err != nil {
			return err
		}

		res = tx.Where("id = ? AND status = ?", bookingID, models.Booking_PENDING_PAYMENT).
			Delete(&models.Booking{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return ErrBookingStateChanged
		}
		return nil
	})
}

func (r *bookingRepo) FindExpiredPendingBookings(now time.Time, limit int) ([]models.Booking, error) {
	var bookings []models.Booking
	err := preloadBooking(r.DB).
		Where("status = ? AND expires_at < ?", models.Booking_PENDING_PAYMENT, now).
		Order("expires_at ASC").
		Limit(limit).
		Find(&bookings).Error
	if err != nil {
		return nil, err
	}
	return bookings, nil
}

func preloadBooking(db *gorm.DB) *gorm.DB {
	return db.
		Preload("Seats", func(tx *gorm.DB) *gorm.DB {
			return tx.Order("created_at ASC, id ASC")
		}).
		Preload("Payments", func(tx *gorm.DB) *gorm.DB {
			return tx.Order("created_at ASC, id ASC")
		})
}
