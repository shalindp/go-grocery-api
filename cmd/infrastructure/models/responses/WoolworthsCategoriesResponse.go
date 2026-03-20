package responses

type WoolworthsCategoryResponse struct {
	Specials []SpecialsResponse `json:"specials"`
}

type SpecialsResponse struct {
	Label  string           `json:"label"`
	URL    string           `json:"url"`
	Facets []FacetsResponse `json:"dasFacets"`
}

type FacetsResponse struct {
	ProductCount int `json:"productCount"`
}
