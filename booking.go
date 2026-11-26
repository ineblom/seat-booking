package main

import (
	"fmt"
	"sync"
)

type SeatStatus int

const (
	SeatStatusAvailable SeatStatus = iota
	SeatStatusOnHold
	SeatStatusBooked
)

type Seat struct {
	Status     SeatStatus
	CustomerID int
}

type SeatRange struct {
	Col   int
	Row   int
	Count int
}

const cols = 9
const rows = 5

var seatsMutex sync.Mutex
var seats      [rows][cols]Seat

func seatPosIsValid(seatCol int, seatRow int) bool {
	isValidCol := seatCol >= 0 && seatCol < cols
	isValidRow := seatRow >= 0 && seatRow < rows
	return isValidCol && isValidRow
}

func seatRangeIsValid(seatRange SeatRange) bool {
	// we only need to check first and last seats.
	firstSeatIsValid := seatPosIsValid(seatRange.Col, seatRange.Row)
	lastSeatIsValid  := seatPosIsValid(seatRange.Col + seatRange.Count - 1, seatRange.Row)

	return firstSeatIsValid && lastSeatIsValid && seatRange.Count > 0
}

func seatsEqual(seatRange SeatRange, customerID int, status SeatStatus) bool {
	equals := true

	for seatOffset := range seatRange.Count {
		seat := &seats[seatRange.Row][seatRange.Col + seatOffset]

		if seat.CustomerID != customerID || seat.Status != status {
			equals = false
		}
	}

	return equals
}

func HoldSeats(customerID int, seatRange SeatRange) {
	if customerID != 0 && seatRangeIsValid(seatRange) {
		seatsMutex.Lock()

		// Check availability
		seatsAreAvailable := seatsEqual(seatRange, 0, SeatStatusAvailable)

		// Put on hold.
		if seatsAreAvailable {
			for seatOffset := range seatRange.Count {
				seat := &seats[seatRange.Row][seatRange.Col + seatOffset]
				seat.Status = SeatStatusOnHold
				seat.CustomerID = customerID
			}
		}

		seatsMutex.Unlock()
	}
}

func CancelHold(customerID int, seatRange SeatRange) {
	if customerID != 0 && seatRangeIsValid(seatRange) {
		seatsMutex.Lock()

		// Seats on hold by customer.
		seatsAreValid := seatsEqual(seatRange, customerID, SeatStatusOnHold)

		// Mark as available.
		if seatsAreValid {
			for seatOffset := range seatRange.Count {
				seat := &seats[seatRange.Row][seatRange.Col + seatOffset]

				seat.Status     = SeatStatusAvailable
				seat.CustomerID = 0
			}
		}

		seatsMutex.Unlock()
	}
}

func ConfirmPayment(customerID int, seatRange SeatRange) {
	if customerID != 0 && seatRangeIsValid(seatRange) {
		seatsMutex.Lock()

		// Seats on hold by customer.
		seatsAreValid := seatsEqual(seatRange, customerID, SeatStatusOnHold)

		// Mark as booked.
		if seatsAreValid {
			for seatOffset := range seatRange.Count {
				seats[seatRange.Row][seatRange.Col + seatOffset].Status = SeatStatusBooked
			}
		}

		seatsMutex.Unlock()
	}
}

func resetSeats() {
	seatsMutex.Lock()
	seats = [rows][cols]Seat{}
	seatsMutex.Unlock()
}

var failures int

func check(name string, seatRange SeatRange, status SeatStatus, customerID int) {
	if seatsEqual(seatRange, customerID, status) {
		fmt.Println("PASS", name)
	} else {
		fmt.Println("FAIL", name)
		failures++
	}
}

func main() {
	r := SeatRange{Col: 2, Row: 1, Count: 3}

	resetSeats()
	HoldSeats(1, r)
	check("hold seats", r, SeatStatusOnHold, 1)

	HoldSeats(2, SeatRange{Col: 4, Row: 1, Count: 2})
	check("cannot hold overlapping seats", SeatRange{Col: 5, Row: 1, Count: 1}, SeatStatusAvailable, 0)

	ConfirmPayment(2, r)
	check("cannot pay for another customer's hold", r, SeatStatusOnHold, 1)

	ConfirmPayment(1, r)
	check("confirm payment", r, SeatStatusBooked, 1)

	CancelHold(1, r)
	check("cannot cancel booked seats", r, SeatStatusBooked, 1)

	resetSeats()
	HoldSeats(1, r)
	CancelHold(1, r)
	check("cancel hold", r, SeatStatusAvailable, 0)

	HoldSeats(0, r)
	check("customer 0 is rejected", r, SeatStatusAvailable, 0)

	HoldSeats(1, SeatRange{Col: cols - 1, Row: 0, Count: 2})
	check("range past end of row is rejected", SeatRange{Col: cols - 1, Row: 0, Count: 1}, SeatStatusAvailable, 0)

	// Concurrency: customers race for overlapping ranges; each must get all or nothing.
	resetSeats()
	var wg sync.WaitGroup
	for customerID := 1; customerID <= cols-2; customerID++ {
		wg.Go(func() {
			HoldSeats(customerID, SeatRange{Col: customerID - 1, Row: 0, Count: 3})
		})
	}
	wg.Wait()
	owned := map[int]int{}
	for col := range cols {
		if seats[0][col].Status == SeatStatusOnHold {
			owned[seats[0][col].CustomerID]++
		}
	}
	allOrNothing := len(owned) > 0
	for _, n := range owned {
		if n != 3 {
			allOrNothing = false
		}
	}
	if allOrNothing {
		fmt.Println("PASS concurrent holds are all-or-nothing")
	} else {
		fmt.Println("FAIL concurrent holds are all-or-nothing", owned)
		failures++
	}

	fmt.Printf("\n%d failure(s)\n", failures)
}
