package analytics

func AnalyzeSales(sales []Sale) Report {
	report := Report{RevenueByCategory: make(map[string]int64)}
	unitsByProduct := make(map[string]int)
	for _, sale := range sales {
		if sale.Cancelled {
			continue
		}
		if sale.Product == "" || sale.Category == "" || sale.Quantity <= 0 || sale.UnitPriceKopecks <= 0 {
			report.InvalidSales++
			continue
		}
		amount := int64(sale.Quantity) * sale.UnitPriceKopecks
		report.RevenueKopecks += amount
		report.UnitsSold += sale.Quantity
		report.RevenueByCategory[sale.Category] += amount
		unitsByProduct[sale.Product] += sale.Quantity
	}
	report.TopProduct = topProduct(unitsByProduct)
	return report
}

func topProduct(unitsByProduct map[string]int) string {
	var leader string
	var maxUnits int
	for product, units := range unitsByProduct {
		if units > maxUnits || units == maxUnits && product < leader {
			leader = product
			maxUnits = units
		}
	}
	return leader
}
