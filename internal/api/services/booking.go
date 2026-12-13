package services

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/niteshswarnakar/ticket_booking_system/internal/api/repo"
	"github.com/niteshswarnakar/ticket_booking_system/internal/app_errors"
	"github.com/niteshswarnakar/ticket_booking_system/internal/models"
	"github.com/niteshswarnakar/ticket_booking_system/internal/view"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const (
	bookingHoldDuration = 6 * time.Minute

	bookingExpiryBatchSize = 100

	declineCardLastFour = "0000"
)

type bookingService struct {
	bookingRepo repo.IBookingRepo
	eventRepo   repo.IEventRepo
}

type IBookingService interface {
	CreateBooking(userID, idempotencyKey string, req *view.CreateBookingRequest) (*view.BookingResponse, error)
	SelectSeat(userID, bookingID, seatID string) (*view.BookingResponse, error)
	RemoveSeat(userID, bookingID, seatID string) (*view.BookingResponse, error)
	GetBooking(userID, id string) (*view.BookingResponse, error)
	PayBooking(userID, id string, req *view.PayBookingRequest) (*view.BookingResponse, error)
	ReleaseBooking(userID, id string) (*view.BookingResponse, error)
	ExpireStaleBookings() (int, error)
}

func NewBookingService(bookingRepo repo.IBookingRepo, eventRepo repo.IEventRepo) IBookingService {
	return &bookingService{bookingRepo: bookingRepo, eventRepo: eventRepo}
}

func replayBookingResponse(existing *models.Booking, requestHash string) (*view.BookingResponse, error) {
	if existing.RequestHash != requestHash {
		return nil, app_errors.NewConflictError("idempotency key reused with a different request")
	}
	return buildBookingResponse(existing), nil
}

func (s *bookingService) CreateBooking(userID, idempotencyKey string, req *view.CreateBookingRequest) (*view.BookingResponse, error) {
	requestHash := bookingRequestHash(req.EventID, req.SeatIDs)
	if existing, err := s.bookingRepo.GetBookingByUserAndIdempotencyKey(userID, idempotencyKey); err == nil {
		return replayBookingResponse(existing, requestHash)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, app_errors.WithContextError("CreateBooking: idempotency lookup failed", err)
	}

	seatIDs, err := uniqueSeatIDs(req.SeatIDs)
	if err != nil {
		return nil, err
	}

	event, err := s.eventRepo.GetEventByID(req.EventID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, app_errors.NewNotFoundError("event not found")
		}
		return nil, app_errors.WithContextError("CreateBooking: event lookup failed", err)
	}

	seats, err := s.bookingRepo.GetSeatsByIDs(seatIDs)
	if err != nil {
		return nil, app_errors.WithContextError("CreateBooking: seat lookup failed", err)
	}
	if len(seats) != len(seatIDs) {
		return nil, app_errors.NewBadRequestError("one or more seats were not found")
	}

	tierByID := make(map[string]models.TicketTier, len(event.TicketTiers))
	for _, tier := range event.TicketTiers {
		tierByID[tier.ID] = tier
	}

	snapshots := make([]models.BookingSeat, 0, len(seats))
	var totalPrice int64
	for i := range seats {
		seat := seats[i]
		if seat.EventID != event.ID {
			return nil, app_errors.NewBadRequestError(fmt.Sprintf("seat %s does not belong to this event", seat.SeatLabel))
		}
		if seat.Status != models.Seat_AVAILABLE {
			return nil, app_errors.NewConflictError(fmt.Sprintf("seat %s is not available", seat.SeatLabel))
		}
		tier, ok := tierByID[seat.TicketTierID]
		if !ok {
			return nil, app_errors.WithContextError("CreateBooking: seat tier missing",
				fmt.Errorf("seat %s references unknown tier %s", seat.SeatLabel, seat.TicketTierID))
		}
		totalPrice += tier.PriceDollar
		snapshots = append(snapshots, models.BookingSeat{
			EventSeatID:     seat.ID,
			SeatLabel:       seat.SeatLabel,
			TicketTierName:  string(tier.Name),
			UnitPriceDollar: tier.PriceDollar,
		})
	}

	booking := &models.Booking{
		BookingReference:  generateBookingReference(),
		EventID:           event.ID,
		UserID:            userID,
		Status:            models.Booking_PENDING_PAYMENT,
		TotalAmountDollar: totalPrice,
		ExpiresAt:         time.Now().Add(bookingHoldDuration),
		IdempotencyKey:    idempotencyKey,
		RequestHash:       bookingRequestHash(event.ID, seatIDs),
	}

	if err := s.bookingRepo.CreateBooking(booking, snapshots); err != nil {
		if errors.Is(err, repo.ErrSeatsUnavailable) {
			return nil, app_errors.NewConflictError("one or more seats are no longer available")
		}
		if strings.Contains(err.Error(), "duplicate key value") {
			if existing, lookupErr := s.bookingRepo.GetBookingByUserAndIdempotencyKey(userID, idempotencyKey); lookupErr == nil {
				return replayBookingResponse(existing, requestHash)
			}
		}
		return nil, app_errors.WithContextError("CreateBooking: repository failed", err)
	}

	booking.Seats = snapshots
	return buildBookingResponse(booking), nil
}

func (s *bookingService) GetBooking(userID, id string) (*view.BookingResponse, error) {
	booking, err := s.bookingRepo.GetBookingByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, app_errors.NewNotFoundError("booking not found")
		}
		return nil, app_errors.WithContextError("GetBooking: repository failed", err)
	}
	if booking.UserID != userID {
		return nil, app_errors.NewNotFoundError("booking not found")
	}
	return buildBookingResponse(booking), nil
}

func (s *bookingService) PayBooking(userID, id string, req *view.PayBookingRequest) (*view.BookingResponse, error) {
	booking, err := s.bookingRepo.GetBookingByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, app_errors.NewNotFoundError("booking not found")
		}
		return nil, app_errors.WithContextError("PayBooking: repository failed", err)
	}
	if booking.UserID != userID {
		return nil, app_errors.NewNotFoundError("booking not found")
	}
	if booking.Status != models.Booking_PENDING_PAYMENT {
		return nil, app_errors.NewConflictError("booking is not pending payment")
	}

	seatIDs := bookingSeatIDs(booking)
	if time.Now().After(booking.ExpiresAt) {
		_ = s.bookingRepo.ExpireBooking(booking.ID, seatIDs)
		return nil, app_errors.NewConflictError("booking has expired")
	}

	success := strings.TrimSpace(req.CardLastFour) != declineCardLastFour
	paymentStatus := models.Payment_SUCCEEDED
	if !success {
		paymentStatus = models.Payment_FAILED
	}
	txnRef := "TXN-" + strings.ToUpper(uuid.NewString()[:12])
	payment := &models.Payment{
		BookingID:            booking.ID,
		AmountDollar:         booking.TotalAmountDollar,
		Status:               paymentStatus,
		TransactionReference: &txnRef,
	}

	if err := s.bookingRepo.CompletePayment(booking.ID, payment, seatIDs, success); err != nil {
		// Deadlock-detected can still surface from other lock-order pairings
		// (e.g. racing seat append); Postgres aborted this tx, so the racing
		// operation won — report it as a state conflict, not a 500.
		if errors.Is(err, repo.ErrBookingStateChanged) || strings.Contains(err.Error(), "deadlock detected") {
			return nil, app_errors.NewConflictError("booking state changed concurrently")
		}
		return nil, app_errors.WithContextError("PayBooking: repository failed", err)
	}

	updated, err := s.bookingRepo.GetBookingByID(id)
	if err != nil {
		return nil, app_errors.WithContextError("PayBooking: reload failed", err)
	}
	return buildBookingResponse(updated), nil
}

func (s *bookingService) SelectSeat(userID, bookingID, seatID string) (*view.BookingResponse, error) {
	booking, err := s.loadPendingBookingForUser("SelectSeat", userID, bookingID)
	if err != nil {
		return nil, err
	}
	if bookingHasSeat(booking, seatID) {
		return buildBookingResponse(booking), nil
	}

	event, err := s.eventRepo.GetEventByID(booking.EventID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, app_errors.NewNotFoundError("event not found")
		}
		return nil, app_errors.WithContextError("SelectSeat: event lookup failed", err)
	}

	seats, err := s.bookingRepo.GetSeatsByIDs([]string{seatID})
	if err != nil {
		return nil, app_errors.WithContextError("SelectSeat: seat lookup failed", err)
	}
	if len(seats) != 1 {
		return nil, app_errors.NewBadRequestError("seat not found")
	}
	seat := seats[0]
	if seat.EventID != booking.EventID {
		return nil, app_errors.NewBadRequestError(fmt.Sprintf("seat %s does not belong to this event", seat.SeatLabel))
	}
	if seat.Status != models.Seat_AVAILABLE {
		return nil, app_errors.NewConflictError(fmt.Sprintf("seat %s is not available", seat.SeatLabel))
	}

	var tier *models.TicketTier
	for i := range event.TicketTiers {
		if event.TicketTiers[i].ID == seat.TicketTierID {
			tier = &event.TicketTiers[i]
			break
		}
	}
	if tier == nil {
		return nil, app_errors.WithContextError("SelectSeat: seat tier missing",
			fmt.Errorf("seat %s references unknown tier %s", seat.SeatLabel, seat.TicketTierID))
	}

	snapshot := models.BookingSeat{
		EventSeatID:     seat.ID,
		SeatLabel:       seat.SeatLabel,
		TicketTierName:  string(tier.Name),
		UnitPriceDollar: tier.PriceDollar,
	}
	if err := s.bookingRepo.CreateBookingSeatAndUpdateEventSeat(bookingID, snapshot); err != nil {
		if errors.Is(err, repo.ErrSeatsUnavailable) {
			return nil, app_errors.NewConflictError(fmt.Sprintf("seat %s is no longer available", seat.SeatLabel))
		}
		if errors.Is(err, repo.ErrBookingStateChanged) {
			return nil, app_errors.NewConflictError("booking state changed concurrently")
		}

		// A concurrent select of the same seat won the race; the booking
		if strings.Contains(err.Error(), "duplicate key value") {
			if updated, lookupErr := s.bookingRepo.GetBookingByID(bookingID); lookupErr == nil && bookingHasSeat(updated, seatID) {
				// return the updated stat of available bookings
				return buildBookingResponse(updated), nil
			}
		}
		return nil, app_errors.WithContextError("SelectSeat: repository failed", err)
	}

	updated, err := s.bookingRepo.GetBookingByID(bookingID)
	if err != nil {
		return nil, app_errors.WithContextError("SelectSeat: reload failed", err)
	}
	return buildBookingResponse(updated), nil
}

func (s *bookingService) RemoveSeat(userID, bookingID, seatID string) (*view.BookingResponse, error) {
	booking, err := s.loadPendingBookingForUser("RemoveSeat", userID, bookingID)
	if err != nil {
		return nil, err
	}
	if !bookingHasSeat(booking, seatID) {
		return buildBookingResponse(booking), nil
	}

	if err := s.bookingRepo.RemoveSeatFromBooking(bookingID, seatID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Lost a race with a duplicate un-tap; seat already removed.
			if updated, lookupErr := s.bookingRepo.GetBookingByID(bookingID); lookupErr == nil {
				return buildBookingResponse(updated), nil
			} else if errors.Is(lookupErr, gorm.ErrRecordNotFound) {
				return buildDeletedBookingResponse(booking), nil
			}
		}
		if errors.Is(err, repo.ErrBookingStateChanged) {
			return nil, app_errors.NewConflictError("booking state changed concurrently")
		}
		return nil, app_errors.WithContextError("RemoveSeat: repository failed", err)
	}

	updated, err := s.bookingRepo.GetBookingByID(bookingID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return buildDeletedBookingResponse(booking), nil
	}
	if err != nil {
		return nil, app_errors.WithContextError("RemoveSeat: reload failed", err)
	}
	return buildBookingResponse(updated), nil
}

func (s *bookingService) loadPendingBookingForUser(op, userID, bookingID string) (*models.Booking, error) {
	booking, err := s.bookingRepo.GetBookingByID(bookingID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, app_errors.NewNotFoundError("booking not found")
		}
		return nil, app_errors.WithContextError(op+": booking lookup failed", err)
	}
	if booking.UserID != userID {
		return nil, app_errors.NewNotFoundError("booking not found")
	}
	if booking.Status != models.Booking_PENDING_PAYMENT {
		return nil, app_errors.NewConflictError("booking is not in pending")
	}
	if time.Now().After(booking.ExpiresAt) {
		if err := s.bookingRepo.ExpireBooking(booking.ID, bookingSeatIDs(booking)); err != nil {
			logrus.Error(err.Error())
		}
		return nil, app_errors.NewConflictError("booking has expired")
	}
	return booking, nil
}

func (s *bookingService) ReleaseBooking(userID, id string) (*view.BookingResponse, error) {
	booking, err := s.bookingRepo.GetBookingByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, app_errors.NewNotFoundError("booking not found")
		}
		return nil, app_errors.WithContextError("ReleaseBooking: repository failed", err)
	}
	// Another user's booking is reported as not found rather than leaked.
	if booking.UserID != userID {
		return nil, app_errors.NewNotFoundError("booking not found")
	}
	if booking.Status != models.Booking_PENDING_PAYMENT {
		return nil, app_errors.NewConflictError("booking is not pending payment")
	}

	if err := s.bookingRepo.ExpireBooking(booking.ID, bookingSeatIDs(booking)); err != nil {
		if errors.Is(err, repo.ErrBookingStateChanged) {
			return nil, app_errors.NewConflictError("booking state changed concurrently")
		}
		return nil, app_errors.WithContextError("ReleaseBooking: repository failed", err)
	}
	return buildDeletedBookingResponse(booking), nil
}

func (s *bookingService) ExpireStaleBookings() (int, error) {
	expired, err := s.bookingRepo.FindExpiredPendingBookings(time.Now(), bookingExpiryBatchSize)
	if err != nil {
		return 0, err
	}

	released := 0
	for i := range expired {
		err := s.bookingRepo.ExpireBooking(expired[i].ID, bookingSeatIDs(&expired[i]))
		if err != nil {
			if errors.Is(err, repo.ErrBookingStateChanged) {
				continue
			}
			log.Printf("booking expiry: release %s failed: %v", expired[i].BookingReference, err)
			continue
		}
		released++
	}
	return released, nil
}

func buildBookingResponse(booking *models.Booking) *view.BookingResponse {
	seatResponses := make([]view.BookingSeatResponse, 0, len(booking.Seats))
	for _, seat := range booking.Seats {
		seatResponses = append(seatResponses, view.BookingSeatResponse{
			SeatID:      seat.EventSeatID,
			Label:       seat.SeatLabel,
			Tier:        models.TicketTierName(seat.TicketTierName),
			PriceDollar: seat.UnitPriceDollar,
		})
	}

	paymentResponses := make([]view.PaymentResponse, 0, len(booking.Payments))
	for _, payment := range booking.Payments {
		paymentResponses = append(paymentResponses, view.PaymentResponse{
			ID:                   payment.ID,
			Status:               payment.Status,
			AmountDollar:         payment.AmountDollar,
			TransactionReference: payment.TransactionReference,
		})
	}

	return &view.BookingResponse{
		ID:                booking.ID,
		BookingReference:  booking.BookingReference,
		EventID:           booking.EventID,
		UserID:            booking.UserID,
		Status:            booking.Status,
		TotalAmountDollar: booking.TotalAmountDollar,
		ExpiresAt:         booking.ExpiresAt,
		Seats:             seatResponses,
		Payments:          paymentResponses,
	}
}

func bookingSeatIDs(booking *models.Booking) []string {
	ids := make([]string, 0, len(booking.Seats))
	for _, seat := range booking.Seats {
		ids = append(ids, seat.EventSeatID)
	}
	return ids
}

func buildDeletedBookingResponse(booking *models.Booking) *view.BookingResponse {
	return &view.BookingResponse{
		ID:                booking.ID,
		BookingReference:  booking.BookingReference,
		EventID:           booking.EventID,
		UserID:            booking.UserID,
		Status:            booking.Status,
		TotalAmountDollar: 0,
		ExpiresAt:         booking.ExpiresAt,
		Seats:             []view.BookingSeatResponse{},
		Payments:          []view.PaymentResponse{},
	}
}

func bookingHasSeat(booking *models.Booking, seatID string) bool {
	for _, seat := range booking.Seats {
		if seat.EventSeatID == seatID {
			return true
		}
	}
	return false
}

func uniqueSeatIDs(ids []string) ([]string, error) {
	seen := make(map[string]bool, len(ids))
	unique := make([]string, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			return nil, app_errors.NewBadRequestError("seat_ids contains duplicates")
		}
		seen[id] = true
		unique = append(unique, id)
	}
	return unique, nil
}

func generateBookingReference() string {
	return "BK-" + strings.ToUpper(uuid.NewString()[:8])
}

func bookingRequestHash(eventID string, seatIDs []string) string {
	sorted := append([]string(nil), seatIDs...)
	sort.Strings(sorted)
	sum := sha256.Sum256([]byte(eventID + "|" + strings.Join(sorted, ",")))
	return hex.EncodeToString(sum[:])
}
