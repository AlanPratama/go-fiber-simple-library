package enum

type RentStatus string

const (
	RentStatusBorrowed RentStatus = "BORROWED"
	RentStatusReturned RentStatus = "RETURNED"
	RentStatusLate     RentStatus = "LATE"
)
