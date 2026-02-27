package filter

type QueryProductFilter struct {
	ParsingId int64
	Category  string // Category as substring of category
	Brand     string // Brand as substring of brand
	Name      string // Name as substring of name
	MinPrice  int    // price >= PriceFrom
	MaxPrice  int    // price <= PriceFrom
}
