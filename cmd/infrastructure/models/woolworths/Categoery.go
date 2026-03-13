package woolworths

type Category struct {
	Specials []struct {
		Label string `json:"label"`
		URL   string `json:"url"`
	} `json:"specials"`
}
