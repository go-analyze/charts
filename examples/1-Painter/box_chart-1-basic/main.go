package main

import (
	"os"

	"github.com/go-analyze/charts"
)

/*
Example basic box chart with pre-computed summary statistics (min, quartiles,
max) for each group.
*/

func main() {
	boxData := []charts.BoxData{
		{Min: 20, Q1: 40, Median: 55, Q3: 70, Max: 90},
		{Min: 10, Q1: 30, Median: 45, Q3: 60, Max: 80},
		{Min: 25, Q1: 35, Median: 50, Q3: 65, Max: 85},
		{Min: 15, Q1: 45, Median: 60, Q3: 75, Max: 95},
		{Min: 30, Q1: 40, Median: 48, Q3: 72, Max: 88},
	}

	opt := charts.NewBoxOptionWithData(boxData)
	opt.Title = charts.TitleOption{
		Text: "Box Chart",
		FontStyle: charts.FontStyle{
			FontSize: 16,
		},
	}
	opt.XAxis = charts.XAxisOption{
		Labels: []string{"Group A", "Group B", "Group C", "Group D", "Group E"},
	}
	opt.Legend = charts.LegendOption{
		SeriesNames: []string{"Distribution"},
		Show:        charts.Ptr(true),
	}

	painterOptions := charts.PainterOptions{
		OutputFormat: charts.ChartOutputPNG,
		Width:        600,
		Height:       400,
	}
	p := charts.NewPainter(painterOptions)

	if err := p.BoxChart(opt); err != nil {
		panic(err)
	} else if buf, err := p.Bytes(); err != nil {
		panic(err)
	} else if err := os.WriteFile("box_basic.png", buf, 0644); err != nil {
		panic(err)
	}
}
