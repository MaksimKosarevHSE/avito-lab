package position

import "time"

type ListFilter struct {
	From  *time.Time
	To    *time.Time
	Limit uint64
}
