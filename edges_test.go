package analytics_test

import (
	"reflect"
	"slices"
	"testing"

	analytics "example.com/sales-analytics"
)

func TestEmptyReport(t *testing.T) {
	for _, input := range [][]analytics.Sale{nil, {}, {{Cancelled: true}}} {
		r := analytics.AnalyzeSales(input)
		if !reflect.DeepEqual(r, analytics.Report{RevenueByCategory: map[string]int64{}}) {
			t.Fatalf("bad empty report: %+v", r)
		}
	}
}

func TestTieAndInput(t *testing.T) {
	sales := []analytics.Sale{
		{Product: "Чай", Category: "A", Quantity: 2, UnitPriceKopecks: 10},
		{Product: "Вода", Category: "B", Quantity: 1, UnitPriceKopecks: 20},
		{Product: "Вода", Category: "A", Quantity: 1, UnitPriceKopecks: 12},
	}
	before := slices.Clone(sales)
	for i := 0; i < 30; i++ {
		got := analytics.AnalyzeSales(sales)
		if got.TopProduct != "Вода" || got.RevenueByCategory["A"] != 32 || got.RevenueByCategory["B"] != 20 || got.UnitsSold != 4 || got.RevenueKopecks != 52 {
			t.Fatal(got)
		}
		if !slices.Equal(sales, before) {
			t.Fatal("input modified")
		}
		got.RevenueByCategory["A"] = 0
	}
}
