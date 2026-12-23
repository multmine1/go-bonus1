package analytics_test

import (
	"reflect"
	"slices"
	"testing"

	analytics "example.com/sales-analytics"
)

func TestAnalyzeSalesEmptyReport(t *testing.T) {
	for _, input := range [][]analytics.Sale{nil, {}, {{Cancelled: true}}} {
		got := analytics.AnalyzeSales(input)
		if !reflect.DeepEqual(got, analytics.Report{RevenueByCategory: map[string]int64{}}) {
			t.Fatalf("AnalyzeSales(%v) = %+v, want empty report", input, got)
		}
	}
}

func tiedSales() []analytics.Sale {
	return []analytics.Sale{
		{Product: "Чай", Category: "A", Quantity: 2, UnitPriceKopecks: 10},
		{Product: "Вода", Category: "B", Quantity: 1, UnitPriceKopecks: 20},
		{Product: "Вода", Category: "A", Quantity: 1, UnitPriceKopecks: 12},
	}
}

func TestAnalyzeSalesTopProductTie(t *testing.T) {
	sales := tiedSales()
	for range len(sales) {
		got := analytics.AnalyzeSales(sales)
		if got.TopProduct != "Вода" {
			t.Errorf("AnalyzeSales(%v).TopProduct = %q, want Вода", sales, got.TopProduct)
		}
		sales = append(sales[1:], sales[0])
	}
}

func TestAnalyzeSalesKeepsInput(t *testing.T) {
	sales := tiedSales()
	before := slices.Clone(sales)
	analytics.AnalyzeSales(sales)
	if !slices.Equal(sales, before) {
		t.Fatalf("sales = %v, want %v", sales, before)
	}
}

func TestAnalyzeSalesSeparateReports(t *testing.T) {
	sales := tiedSales()
	first := analytics.AnalyzeSales(sales)
	first.RevenueByCategory["A"] = 0
	got := analytics.AnalyzeSales(sales)
	want := analytics.Report{
		RevenueKopecks:    52,
		UnitsSold:         4,
		RevenueByCategory: map[string]int64{"A": 32, "B": 20},
		TopProduct:        "Вода",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AnalyzeSales() = %+v, want %+v", got, want)
	}
}

func TestAnalyzeSalesRejectsInvalidSales(t *testing.T) {
	for name, sale := range map[string]analytics.Sale{
		"empty product":     {Category: "A", Quantity: 1, UnitPriceKopecks: 10},
		"empty category":    {Product: "Чай", Quantity: 1, UnitPriceKopecks: 10},
		"zero quantity":     {Product: "Чай", Category: "A", UnitPriceKopecks: 10},
		"negative quantity": {Product: "Чай", Category: "A", Quantity: -1, UnitPriceKopecks: 10},
		"zero price":        {Product: "Чай", Category: "A", Quantity: 1},
		"negative price":    {Product: "Чай", Category: "A", Quantity: 1, UnitPriceKopecks: -10},
	} {
		t.Run(name, func(t *testing.T) {
			got := analytics.AnalyzeSales([]analytics.Sale{sale})
			want := analytics.Report{InvalidSales: 1, RevenueByCategory: map[string]int64{}}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("AnalyzeSales() = %+v, want %+v", got, want)
			}
		})
	}
}
