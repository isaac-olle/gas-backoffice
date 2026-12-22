package totals

// Total is a counter read from the totals projection. It is a plain record, not an aggregate.
// GroupId is empty for the global counter, exactly as the projection stores it.
type Total struct {
	TableName string `json:"table_name"`
	GroupType string `json:"group_type"`
	GroupId   string `json:"group_id"`
	Total     int64  `json:"total"`
}
