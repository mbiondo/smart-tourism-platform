# Booking & Transaction Service

Coordinates reservations and handles high-concurrency availability locks.

## Responsibilities
- **Booking Engine:** Managing the reservation state machine.
- **Transaction Coordination:** Ensuring atomicity between payment and booking.
- **Availability Guard:** Using distributed locks to prevent overbooking.

## Data Management
- **Source of Truth:** PostgreSQL (Tenant-specific schemas).
- **Entities:**
    - `Bookings`: TenantID, UserID, AssetID, DateRange, Status, TotalPrice.
    - `Transactions`: PaymentID, GatewayRef, Status, Currency.
- **Cache:** Redis for high-speed availability counters and ephemeral locks.

## Messaging (Event-Driven)
- **Publishes:**
    - `booking.created`: Triggers confirmation email (Worker).
    - `booking.payment.required`: Triggers payment gateway redirect.
    - `booking.confirmed`: Notifies Catalog to decrease availability.
- **Consumes:**
    - `payment.received`: Confirms the financial side of the booking.
    - `payment.failed`: Cancels the reservation and releases locks.

## Standards & Protocols
- **State Machine:** Deterministic lifecycle management.
- **Payments:** PCI-DSS compliant patterns (No card data stored).
- **Consistency:** Saga Pattern for distributed transactions.
