package woolworths

type CategoryResponse struct {
	Specials []Specials `json:"specials"`
}

type Specials struct {
	Label  string   `json:"label"`
	URL    string   `json:"url"`
	Facets []Facets `json:"dasFacets"`
}

type Facets struct {
	ProductCount int `json:"productCount"`
}
