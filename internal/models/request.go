package models


type JobListQueryParams  struct {
	Query string
	Posted string	
	Location string
	CompanyID string
	Sort string
	Offset uint
	Limit  uint

}
