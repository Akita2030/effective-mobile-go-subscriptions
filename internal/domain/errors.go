package domain

import "errors"

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrInvalidPeriod        = errors.New("invalid period")
	ErrInvalidDates         = errors.New("invalid dates")
)
