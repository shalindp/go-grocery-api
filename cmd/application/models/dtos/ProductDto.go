package dtos

import "github.com/sahilm/fuzzy"

type ProductDto struct {
	ProductId   string
	Barcode     string
	Name        string
	MaxQuantity float64
	ImageUrl    string
	Brand       string
	StoreSkus   []StoreSkuDto
	Score       float64
}

type StoreSkuDto struct {
	ProductId string
	StoreSku  string
	StoreName StoreName
}

type StoreName string

const (
	StoreNameWoolworths StoreName = "Woolworths"
	StoreNamePaknSave   StoreName = "PaknSave"
	StoreNameNewWorld   StoreName = "NewWorld"
)

func ToStoreName(name string) StoreName {
	switch name {
	case "woolworths":
		return StoreNameWoolworths
	case "paknsave":
		return StoreNamePaknSave
	case "newworld":
		return StoreNameNewWorld
	default:
		return StoreName(name)
	}
}

type ProductSearch struct{}

func (ProductSearch) Tokenize(input string) []string {
	input = normalize(input)
	if input == "" {
		return nil
	}
	var tokens []string
	start := 0
	for i, ch := range input {
		if ch == ' ' {
			if i > start {
				tokens = append(tokens, input[start:i])
			}
			start = i + 1
		}
	}
	if start < len(input) {
		tokens = append(tokens, input[start:])
	}
	return tokens
}

func (ProductSearch) CalculateScore(productName, productBrand, searchTerm string, searchTokens []string) float64 {
	score := 0.0

	name := normalize(productName)
	brand := normalize(productBrand)

	nameTokens := ProductSearch{}.Tokenize(name)
	brandTokens := ProductSearch{}.Tokenize(brand)

	if len(name) > 0 && len(searchTerm) > 0 {
		if len(searchTerm) <= len(name) && name[:min(len(searchTerm), len(name))] == searchTerm {
			score += 1000
		}
		if len(searchTerm) <= len(name) && containsString(name, searchTerm) {
			score += 500
		}
	}

	for _, token := range searchTokens {
		for i, nt := range nameTokens {
			if nt == token {
				score += 400 - float64(i*20)
			}
		}
		for i, bt := range brandTokens {
			if bt == token {
				score += 200 - float64(i*10)
			}
		}
	}

	matches := fuzzy.Find(searchTerm, []string{name})
	if len(matches) > 0 {
		score += float64(matches[0].Score) * 1.5
	}

	matches = fuzzy.Find(searchTerm, []string{brand})
	if len(matches) > 0 {
		score += float64(matches[0].Score) * 1.0
	}

	matches = fuzzy.Find(searchTerm, []string{name})
	if len(matches) > 0 {
		score += float64(matches[0].Score)
	}

	return score
}

func normalize(input string) string {
	if input == "" {
		return ""
	}
	result := make([]rune, 0, len(input))
	for _, ch := range input {
		if (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == ' ' {
			result = append(result, ch)
		}
	}
	return string(result)
}

func containsString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
