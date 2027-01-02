package httpx

type Link struct {
	Href      string `json:"href"`
	Type      string `json:"type,omitempty" validate:"optional"`
	Templated bool   `json:"templated,omitempty" validate:"optional"`
}

type Links map[string]Link
type Collection[T any] struct {
	Items        []T   `json:"items"`
	Page         int   `json:"page"`
	ItemsPerPage int   `json:"items_per_page"`
	TotalItems   int   `json:"total_items"`
	Links        Links `json:"_links"`
}
