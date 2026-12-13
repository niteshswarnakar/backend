## 4. Preventing Concurrent Double-Booking

### The problem

Multiple users may attempt to reserve the same seat at almost exactly the same time.

For example, User A and User B may both select seat H4 while it is still available.

Without proper concurrency control, both requests could read the seat as available and attempt to reserve it, resulting in double-booking.

### Our approach: PostgreSQL transaction-based concurrency control

PostgreSQL is responsible for coordinating concurrent modifications to seat inventory.

Every reservation operation executes within a database transaction.

The reservation process:

1. Begin a database transaction.
2. Lock the requested seat row using `SELECT FOR UPDATE`, or use an equivalent atomic conditional update.
3. Check whether the seat is still available.
4. If unavailable, reject the reservation.
5. If available, create or associate the pending booking.
6. Update the seat status to `RESERVED` and assign its `current_booking_id`.
7. Insert the corresponding `booking_seats` record.
8. Commit the transaction.

All related changes are committed atomically.

If multiple users request the same seat, PostgreSQL ensures that only one transaction can successfully reserve it. Competing requests must wait for the lock and then check the latest committed seat status.

Different seats can be reserved concurrently without unnecessarily blocking one another.

## 5. Seat Reservation and Expiration Flow

The application implements a temporary seat reservation mechanism with a six-minute reservation window.

### Selecting the first seat

When a user selects their first available seat:

- The frontend sends a reservation request to the backend.
- The backend validates availability and reserves the seat within a database transaction.
- A new pending booking is created.
- The booking receives an expiration timestamp (`expires_at`) set to six minutes after reservation.
- The frontend starts displaying the six-minute countdown using the expiration timestamp returned by the backend.

A seat is considered reserved only after the backend successfully confirms the reservation.

### Selecting additional seats

Users can select multiple seats within the same active booking.

- Additional seats are associated with the existing booking.
- Each newly selected seat is checked and reserved independently within a transaction.
- All seats share the original booking expiration timestamp.
- Selecting additional seats does not restart or extend the six-minute countdown.

### Deselecting a seat

Users can remove individual seats from their active booking.

- The backend releases the selected seat.
- Its status changes from `RESERVED` to `AVAILABLE`.
- Other seats associated with the booking remain reserved.
- The original six-minute countdown continues without resetting.
- Removing the last seat deletes the booking row; the next tap creates a fresh booking.

### Reservation expiration

When the six-minute reservation period expires:

- The booking row is deleted (bookings only ever carry `PENDING_PAYMENT`, `CONFIRMED`, or `FAILED`).
- All remaining seats associated with that pending booking are released.
- Their statuses change from `RESERVED` to `AVAILABLE`.
- The frontend clears the expired booking and refreshes the seat availability.
- Those seats become available for other users to reserve.

A background worker periodically checks for expired pending bookings and performs the expiration and seat-release operations transactionally.

The reservation API must also handle expired holds safely, even if the background worker has not processed them yet. This prevents stale reservations from blocking new users.

### Payment confirmation

When a user successfully completes the simulated payment before expiration:

- The booking transitions from `PENDING_PAYMENT` to `CONFIRMED`.
- All remaining reserved seats transition to `SOLD`.
- The expiration worker no longer releases those seats.

Payment confirmation and expiration are coordinated through conditional database state transitions so that only one operation can succeed.

## 6. Idempotency

Booking APIs should support idempotency to protect against duplicate submissions caused by network retries or repeated client requests.

An idempotency key identifies a logical booking request.

The database enforces uniqueness for the appropriate user and idempotency-key combination.

If a request is retried with the same key, the backend should return the existing result instead of creating another booking.

The request payload should also be checked against the original request to prevent accidental reuse of an idempotency key with different seat selections.
