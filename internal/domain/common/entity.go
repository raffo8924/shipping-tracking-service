package common

type GenericResponseList struct {
	HasNextPage     bool
	HasPreviousPage bool
	Page            int
	Total           int64
}
