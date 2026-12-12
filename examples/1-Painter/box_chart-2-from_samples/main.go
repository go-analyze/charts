package main

import (
	"math/rand/v2"
	"os"

	"github.com/go-analyze/charts"
)

/*
Example box chart with multiple series built from raw sample data.
Each box is computed via `NewBoxDataFromSamples`, drawing outliers beyond the
1.5*IQR fences as dots. The first series shows labels and a median mark point,
the second a linear trend line over its medians.
*/

// buildSampleBoxes returns four boxes of normal samples stepped up from base.
func buildSampleBoxes(base float64) []charts.BoxData {
	data := make([]charts.BoxData, 0, 4)
	for i := range 4 {
		center := base + float64(i+1)*10
		samples := make([]float64, 0, 120)
		for range 100 {
			samples = append(samples, center+rand.NormFloat64()*5)
		}
		// a few extreme values beyond the whisker fences
		samples = append(samples, center-25, center+28)

		data = append(data, charts.NewBoxDataFromSamples(samples))
	}
	return data
}

func main() {
	opt := charts.NewBoxOptionWithSeries(
		charts.BoxSeries{
			Data: buildSampleBoxes(10),
			Name: "Group A",
			Label: charts.SeriesLabel{
				Show: charts.Ptr(true),
			},
			MedianMarkPoint: charts.SeriesMarkPoint{
				Points: charts.NewSeriesMarkList(charts.SeriesMarkTypeMax),
			},
		},
		charts.BoxSeries{
			Data: buildSampleBoxes(60),
			Name: "Group B",
			MedianTrendLine: []charts.SeriesTrendLine{
				{Type: charts.SeriesTrendTypeLinear, LineColor: charts.ColorRed},
			},
		},
	)
	opt.Title = charts.TitleOption{
		Text: "Box Chart from Samples",
	}
	opt.XAxis = charts.XAxisOption{
		Labels: []string{"Q1", "Q2", "Q3", "Q4"},
	}
	opt.Legend = charts.LegendOption{
		SeriesNames: []string{"Group A", "Group B"},
		Show:        charts.Ptr(true),
	}

	painterOptions := charts.PainterOptions{
		OutputFormat: charts.ChartOutputPNG,
		Width:        700,
		Height:       500,
	}
	p := charts.NewPainter(painterOptions)

	if err := p.BoxChart(opt); err != nil {
		panic(err)
	} else if buf, err := p.Bytes(); err != nil {
		panic(err)
	} else if err := os.WriteFile("box_from_samples.png", buf, 0644); err != nil {
		panic(err)
	}
}
