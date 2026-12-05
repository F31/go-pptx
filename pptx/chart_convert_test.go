package pptx

import (
	"reflect"
	"testing"
)

func TestChartSpecDataRoundTrip(t *testing.T) {
	spec := ChartSpec{
		Type: ChartBar, Title: "Q", X: 1, Y: 2, Width: 3, Height: 4,
		Categories: []string{"A", "B"},
		Series: []ChartSeries{{
			Name: "s", Values: []float64{1, 2},
			Style:     &ChartSeriesStyle{Fill: ChartColor{RGB: "FF0000"}},
			Marker:    &ChartMarker{Symbol: "circle", Size: 8},
			DataLabel: &ChartDataLabel{Show: true, Position: "ctr"},
		}},
		LineSeries:          []ChartSeries{{Name: "l", Values: []float64{2, 3}}},
		SecondaryAxis:       true,
		AreaSeries:          []ChartSeries{{Name: "a", Values: []float64{3, 4}}},
		SecondaryLineSeries: []ChartSeries{{Name: "sl", Values: []float64{5, 6}}},
		SecondaryBarSeries:  []ChartSeries{{Name: "sb", Values: []float64{7, 8}}},
		BarGrouping:         "stacked", LegendPosition: "r",
		LegendHiddenSeries: []int{1}, LegendFontSize: 12,
		LegendOverlay: true, LegendFontFamily: "Arial",
		LegendLayout: &ChartLegendLayout{X: 0.1, Y: 0.2, Width: 0.3, Height: 0.4},
		LegendBorder: &ChartLegendBorder{Width: 12700, Color: "000000"},
		LegendFill:   &ChartLegendFill{Color: "FFFFFF"},
	}
	data := ChartDataFromSpec(spec)
	got := ChartSpecFromData(data, spec.X, spec.Y, spec.Width, spec.Height)
	if !reflect.DeepEqual(got, spec) {
		t.Fatalf("roundtrip mismatch:\n got %#v\nwant %#v", got, spec)
	}
	data.Series[0].Values[0] = 99
	if spec.Series[0].Values[0] == 99 {
		t.Fatal("series slice should be copied")
	}
}
