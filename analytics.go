package analytics

type Sale struct {
	Product          string
	Category         string
	Quantity         int
	UnitPriceKopecks int64
	Cancelled        bool
}

type Report struct {
	RevenueKopecks    int64
	UnitsSold         int
	RevenueByCategory map[string]int64
	TopProduct        string
	InvalidSales      int
}

func AnalyzeSales(sales []Sale) Report {
	report := Report{RevenueByCategory: make(map[string]int64)}
	units := make(map[string]int)
	for _, s := range sales {
		if s.Cancelled {
			continue
		}
		if s.Product == "" || s.Category == "" || s.Quantity <= 0 || s.UnitPriceKopecks <= 0 {
			report.InvalidSales++
			continue
		}
		amount := int64(s.Quantity) * s.UnitPriceKopecks
		report.RevenueKopecks += amount
		report.UnitsSold += s.Quantity
		report.RevenueByCategory[s.Category] += amount
		units[s.Product] += s.Quantity
	}
	for product, n := range units {
		best := units[report.TopProduct]
		if n > best || n == best && product < report.TopProduct {
			report.TopProduct = product
		}
	}
	return report
}
