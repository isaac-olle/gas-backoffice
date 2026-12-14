package criteria

// PageRequest limits a collection query and optionally resumes it at After.
type PageRequest struct {
	Limit int
	After *PageKey
}

type PageKey struct {
	Value string
	ID    string
}

// Page carries one extra row so the HTTP adapter can determine the next cursor.
type Page[T any] struct {
	Items []T
	Total int64
}
