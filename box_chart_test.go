package charts

import (
	"fmt"
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeBasicBoxData() []BoxData {
	return []BoxData{
		{Min: 20, Q1: 40, Median: 55, Q3: 70, Max: 90},
		{Min: 10, Q1: 30, Median: 45, Q3: 60, Max: 80},
		{Min: 25, Q1: 35, Median: 50, Q3: 65, Max: 85, Outliers: []float64{5, 100}},
		{Min: 15, Q1: 45, Median: 60, Q3: 75, Max: 95},
		{Min: 30, Q1: 40, Median: 48, Q3: 72, Max: 88},
	}
}

func makeBasicBoxChartOption() BoxChartOption {
	return BoxChartOption{
		Title: TitleOption{
			Text: "Box Chart",
		},
		Theme:   GetTheme(ThemeVividLight),
		Padding: NewBoxEqual(10),
		XAxis: XAxisOption{
			Labels: []string{"Jan", "Feb", "Mar", "Apr", "May"},
		},
		YAxis: []YAxisOption{
			{
				PreferNiceIntervals: Ptr(true),
			},
		},
		Legend: LegendOption{
			SeriesNames: []string{"Distribution"},
		},
		SeriesList: BoxSeriesList{{Data: makeBasicBoxData()}},
	}
}

func TestBoxChart(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		makeOptions func() BoxChartOption
		pngCRC      uint32
	}{
		{
			name:        "basic",
			makeOptions: makeBasicBoxChartOption,
			pngCRC:      0x32c1075a,
		},
		{
			name: "minimal",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.Title = TitleOption{}
				opt.Legend.Show = Ptr(false)
				return opt
			},
			pngCRC: 0x892bdfeb,
		},
		{
			name: "multiple_series",
			makeOptions: func() BoxChartOption {
				series2 := makeBasicBoxData()
				for i := range series2 {
					series2[i].Min += 20
					series2[i].Q1 += 20
					series2[i].Median += 20
					series2[i].Q3 += 20
					series2[i].Max += 20
				}
				opt := makeBasicBoxChartOption()
				opt.SeriesList = BoxSeriesList{
					{Data: makeBasicBoxData(), Name: "Group A"},
					{Data: series2, Name: "Group B"},
				}
				opt.Legend.SeriesNames = []string{"Group A", "Group B"}
				return opt
			},
			pngCRC: 0xb11a189d,
		},
		{
			name: "custom_width",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.BoxWidth = 0.5
				opt.WhiskerWidth = 2.0
				return opt
			},
			pngCRC: 0x8173cc22,
		},
		{
			name: "whiskers_off",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.ShowWhiskers = Ptr(false)
				return opt
			},
			pngCRC: 0x2b7ab856,
		},
		{
			name: "caps_off",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.ShowCaps = Ptr(false)
				return opt
			},
			pngCRC: 0xdad4280b,
		},
		{
			name: "flat_box",
			makeOptions: func() BoxChartOption {
				data := makeBasicBoxData()
				data[1] = BoxData{Min: 40, Q1: 50, Median: 55, Q3: 50, Max: 70} // flat body
				opt := makeBasicBoxChartOption()
				opt.SeriesList = BoxSeriesList{{Data: data}}
				return opt
			},
			pngCRC: 0xbdc19434,
		},
		{
			name: "zero_range_whisker",
			makeOptions: func() BoxChartOption {
				data := makeBasicBoxData()
				for i := range data { // degenerate boxes, Min == Max
					v := float64(40 + i*10)
					data[i] = BoxData{Min: v, Q1: v, Median: v, Q3: v, Max: v}
				}
				opt := makeBasicBoxChartOption()
				opt.SeriesList = BoxSeriesList{{Data: data}}
				return opt
			},
			pngCRC: 0xa20cfbcf,
		},
		{
			name: "outliers",
			makeOptions: func() BoxChartOption {
				data := makeBasicBoxData()
				for i := range data { // NaN / null outliers must be skipped, valid ones drawn
					data[i].Outliers = []float64{
						math.NaN(), GetNullValue(),
						float64(10 + i*5), data[i].Min - 15, data[i].Max + 20,
					}
				}
				opt := makeBasicBoxChartOption()
				opt.SeriesList = BoxSeriesList{{Data: data}}
				return opt
			},
			pngCRC: 0xef1e7621,
		},
		{
			name: "labels",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.SeriesList[0].Label = SeriesLabel{
					Show: Ptr(true),
				}
				return opt
			},
			pngCRC: 0x8011657a,
		},
		{
			name: "mark_lines",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.SeriesList[0].MinMarkLine = SeriesMarkLine{
					Lines: []SeriesMark{{Type: SeriesMarkTypeMin}},
				}
				opt.SeriesList[0].MaxMarkLine = SeriesMarkLine{
					Lines: []SeriesMark{{Type: SeriesMarkTypeMax}},
				}
				opt.SeriesList[0].MedianMarkLine = SeriesMarkLine{
					Lines: []SeriesMark{{Type: SeriesMarkTypeAverage}},
				}
				return opt
			},
			pngCRC: 0xbc6db58f,
		},
		{
			name: "mark_points",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.SeriesList[0].MinMarkPoint = SeriesMarkPoint{
					Points: []SeriesMark{{Type: SeriesMarkTypeMin}},
				}
				opt.SeriesList[0].MaxMarkPoint = SeriesMarkPoint{
					Points: []SeriesMark{{Type: SeriesMarkTypeMax}},
				}
				return opt
			},
			pngCRC: 0x1eeeb403,
		},
		{
			name: "trend_lines",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.SeriesList[0].MinTrendLine = []SeriesTrendLine{
					{Type: SeriesTrendTypeLinear, LineColor: ColorBlue},
				}
				opt.SeriesList[0].Q1TrendLine = []SeriesTrendLine{
					{Type: SeriesTrendTypeCubic, LineColor: ColorRedAlt1},
				}
				opt.SeriesList[0].MedianTrendLine = []SeriesTrendLine{
					{Type: SeriesTrendTypeSMA, Period: 2, LineColor: ColorRed},
				}
				opt.SeriesList[0].Q3TrendLine = []SeriesTrendLine{
					{Type: SeriesTrendTypeCubic, LineColor: ColorGreen},
				}
				opt.SeriesList[0].MaxTrendLine = []SeriesTrendLine{
					{Type: SeriesTrendTypeEMA, Period: 4, LineColor: ColorBlue},
				}
				return opt
			},
			pngCRC: 0x5d95374a,
		},
		{
			name: "dual_axis",
			makeOptions: func() BoxChartOption {
				data := makeBasicBoxData()
				for i := range data { // scale onto a different axis range
					data[i].Min *= 10
					data[i].Q1 *= 10
					data[i].Median *= 10
					data[i].Q3 *= 10
					data[i].Max *= 10
				}
				opt := makeBasicBoxChartOption()
				opt.YAxis = append(opt.YAxis, YAxisOption{
					PreferNiceIntervals: Ptr(true),
				})
				opt.SeriesList = BoxSeriesList{
					{Data: makeBasicBoxData(), Name: "Primary"},
					{Data: data, YAxisIndex: 1, Name: "Scaled"},
				}
				opt.Legend.SeriesNames = []string{"Primary", "Scaled"}
				return opt
			},
			pngCRC: 0x66cd57d5,
		},
		{
			name: "null_values",
			makeOptions: func() BoxChartOption {
				null := GetNullValue()
				opt := makeBasicBoxChartOption()
				opt.SeriesList = BoxSeriesList{{Data: []BoxData{
					{Min: 20, Q1: 40, Median: 55, Q3: 70, Max: 90}, // valid
					{Min: null, Q1: null, Median: null, Q3: null, Max: null},
					{Min: 25, Q1: 35, Median: 50, Q3: 65, Max: 85},                     // valid
					{Min: 15, Q1: 45, Median: 10, Q3: 75, Max: 95},                     // median outside box
					{Min: GetNullValue(), Q1: 40, Median: 55, Q3: 70, Max: math.NaN()}, // partial null (invalid)
				}}}
				return opt
			},
			pngCRC: 0x57986aac,
		},
		{
			// an invalid box with extreme but out-of-range values must not widen the axis
			name: "invalid_extremes_ignored",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.SeriesList = BoxSeriesList{{Data: []BoxData{
					{Min: 20, Q1: 40, Median: 55, Q3: 70, Max: 90},
					{Min: 5000, Q1: 40, Median: 55, Q3: 70, Max: 9000}, // Min above Q1
					{Min: 25, Q1: 35, Median: 50, Q3: 65, Max: 85},
				}}}
				return opt
			},
			pngCRC: 0xc4a06abb,
		},
		{
			name: "box_margin_zero",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				data2 := makeBasicBoxData()
				for i := range data2 {
					data2[i].Min += 10
					data2[i].Q1 += 10
					data2[i].Median += 10
					data2[i].Q3 += 10
					data2[i].Max += 10
				}
				opt.SeriesList = BoxSeriesList{
					{Data: makeBasicBoxData(), Name: "Group A"},
					{Data: data2, Name: "Group B"},
				}
				opt.BoxMargin = Ptr(0.0)
				return opt
			},
			pngCRC: 0x41901d2e,
		},
		{
			name: "empty_series_list",
			makeOptions: func() BoxChartOption {
				opt := NewBoxOptionWithSeries()
				opt.Padding = NewBoxEqual(10)
				opt.Legend = LegendOption{
					Show:        Ptr(true),
					SeriesNames: []string{"Series A", "Series B"},
				}
				opt.XAxis = XAxisOption{Labels: []string{"Jan", "Feb", "Mar"}}
				opt.YAxis = []YAxisOption{{Show: Ptr(true)}, {Show: Ptr(true)}}
				return opt
			},
			pngCRC: 0x903084f9,
		},
		{
			name: "empty_series",
			makeOptions: func() BoxChartOption {
				opt := NewBoxOptionWithSeries(BoxSeries{})
				opt.Padding = NewBoxEqual(10)
				opt.Legend = LegendOption{
					Show:        Ptr(true),
					SeriesNames: []string{"Series A", "Series B"},
				}
				opt.XAxis = XAxisOption{Labels: []string{"Jan", "Feb", "Mar"}}
				opt.YAxis = []YAxisOption{{Show: Ptr(true)}, {Show: Ptr(true)}}
				return opt
			},
			pngCRC: 0x903084f9,
		},
		{
			name: "many_series",
			makeOptions: func() BoxChartOption {
				const seriesCount = 6
				seriesList := make(BoxSeriesList, 0, seriesCount)
				names := make([]string, 0, seriesCount)
				for i := range seriesCount {
					data := make([]BoxData, 5)
					for j := range data {
						base := float64(20 + i*12 + (j%3)*8)
						data[j] = BoxData{
							Min: base, Q1: base + 6, Median: base + 10,
							Q3: base + 16, Max: base + 22,
						}
					}
					name := fmt.Sprintf("Group %d", i+1)
					seriesList = append(seriesList, BoxSeries{Data: data, Name: name})
					names = append(names, name)
				}
				opt := makeBasicBoxChartOption()
				opt.SeriesList = seriesList
				opt.Legend.SeriesNames = names
				return opt
			},
			pngCRC: 0x1b62dd93,
		},
		{
			name: "large_dataset",
			makeOptions: func() BoxChartOption {
				data := make([]BoxData, 0, 50)
				for i := range 50 {
					base := 20.0 + float64(i%9)*6.0
					data = append(data, BoxData{
						Min: base, Q1: base + 4, Median: base + 8,
						Q3: base + 13, Max: base + 18,
					})
				}
				return BoxChartOption{
					Theme:   GetTheme(ThemeVividLight),
					Padding: NewBoxEqual(10),
					XAxis:   XAxisOption{Show: Ptr(false)}, // hide labels for large dataset
					YAxis: []YAxisOption{
						{PreferNiceIntervals: Ptr(true)},
					},
					SeriesList: BoxSeriesList{{Data: data}},
				}
			},
			pngCRC: 0x9274ba90,
		},
		{
			name: "single_box",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.XAxis.Labels = []string{"Q1"}
				opt.SeriesList = BoxSeriesList{{Data: makeBasicBoxData()[:1]}}
				return opt
			},
			pngCRC: 0x8831517a,
		},
		{
			name: "negative_values",
			makeOptions: func() BoxChartOption {
				data := make([]BoxData, 5)
				for i := range data { // straddle zero to exercise axis scaling
					base := -80.0 + float64(i*15)
					data[i] = BoxData{
						Min: base, Q1: base + 8, Median: base + 14,
						Q3: base + 22, Max: base + 30,
					}
				}
				opt := makeBasicBoxChartOption()
				opt.SeriesList = BoxSeriesList{{Data: data}}
				return opt
			},
			pngCRC: 0xbe4f80cf,
		},
		{
			name: "quartile_marks",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.SeriesList[0].Q1MarkLine = SeriesMarkLine{
					Lines: []SeriesMark{{Type: SeriesMarkTypeAverage}},
				}
				opt.SeriesList[0].Q3MarkPoint = SeriesMarkPoint{
					Points: []SeriesMark{{Type: SeriesMarkTypeMax}},
				}
				return opt
			},
			pngCRC: 0x416ba28d,
		},
		{
			name: "median_bands",
			makeOptions: func() BoxChartOption {
				data := make([]BoxData, 0, 12)
				for i := range 12 {
					base := 30.0 + float64(i%5)*7.0
					data = append(data, BoxData{
						Min: base - 10, Q1: base - 4, Median: base,
						Q3: base + 6, Max: base + 12,
					})
				}
				labels := make([]string, len(data))
				for i := range labels {
					labels[i] = strconv.Itoa(i + 1)
				}
				opt := makeBasicBoxChartOption()
				opt.XAxis.Labels = labels
				opt.SeriesList = BoxSeriesList{{Data: data}}
				opt.SeriesList[0].MedianTrendLine = []SeriesTrendLine{
					{Type: SeriesTrendTypeBollingerUpper, Period: 4},
					{Type: SeriesTrendTypeSMA, Period: 4},
					{Type: SeriesTrendTypeBollingerLower, Period: 4},
				}
				return opt
			},
			pngCRC: 0x71aa176b,
		},
		{
			name: "value_formatter",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.ValueFormatter = func(v float64) string {
					return strconv.FormatFloat(v, 'f', 1, 64) + " ms"
				}
				return opt
			},
			pngCRC: 0x4233d1c6,
		},
		{
			name: "label_formatter",
			makeOptions: func() BoxChartOption {
				opt := makeBasicBoxChartOption()
				opt.SeriesList[0].Label = SeriesLabel{
					Show: Ptr(true),
					LabelFormatter: func(index int, name string, val float64) (string, *LabelStyle) {
						if val >= 60 { // per-point style override, index selects the series
							return "high", &LabelStyle{FontStyle: FontStyle{FontColor: ColorRed}}
						}
						return strconv.FormatFloat(val, 'f', -1, 64), nil
					},
				}
				return opt
			},
			pngCRC: 0x8ca6cfb9,
		},
	}

	for i, tc := range tests {
		t.Run(strconv.Itoa(i)+"-"+tc.name, func(t *testing.T) {
			p := NewPainter(PainterOptions{
				OutputFormat: ChartOutputSVG,
				Width:        800,
				Height:       600,
			})
			r := NewPainter(PainterOptions{
				OutputFormat: ChartOutputPNG,
				Width:        800,
				Height:       600,
			})

			opt := tc.makeOptions()

			validateBoxChartRender(t, p, r, opt, tc.pngCRC)
		})
	}
}

func validateBoxChartRender(t *testing.T, svgP, pngP *Painter, opt BoxChartOption, expectedCRC uint32) {
	t.Helper()

	err := svgP.BoxChart(opt)
	require.NoError(t, err)
	data, err := svgP.Bytes()
	require.NoError(t, err)
	assertTestdataSVG(t, data)

	err = pngP.BoxChart(opt)
	require.NoError(t, err)
	rdata, err := pngP.Bytes()
	require.NoError(t, err)
	assertEqualPNGCRC(t, expectedCRC, rdata)
}

func TestBoxChartError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		makeOptions      func() BoxChartOption
		errorMsgContains string
	}{
		{
			name: "invalid_yaxis_index",
			makeOptions: func() BoxChartOption {
				opt := NewBoxOptionWithSeries(BoxSeries{
					Data: []BoxData{{Min: 1, Q1: 2, Median: 3, Q3: 4, Max: 5}},
				})
				opt.SeriesList[0].YAxisIndex = 2
				return opt
			},
			errorMsgContains: "invalid y-axis index",
		},
		{
			name: "negative_yaxis_index",
			makeOptions: func() BoxChartOption {
				opt := NewBoxOptionWithSeries(BoxSeries{
					Data: []BoxData{{Min: 1, Q1: 2, Median: 3, Q3: 4, Max: 5}},
				})
				opt.SeriesList[0].YAxisIndex = -1
				return opt
			},
			errorMsgContains: "invalid y-axis index",
		},
	}

	for i, tt := range tests {
		t.Run(strconv.Itoa(i)+"-"+tt.name, func(t *testing.T) {
			painterOptions := PainterOptions{
				OutputFormat: ChartOutputSVG,
				Width:        600,
				Height:       400,
			}
			p := NewPainter(painterOptions)
			opt := tt.makeOptions()

			err := p.BoxChart(opt)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errorMsgContains)
		})
	}
}

func TestBoxDataValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		box      BoxData
		expected bool
	}{
		{
			name:     "valid_box",
			box:      BoxData{Min: 10, Q1: 20, Median: 30, Q3: 40, Max: 50},
			expected: true,
		},
		{
			name:     "flat_body",
			box:      BoxData{Min: 10, Q1: 30, Median: 30, Q3: 30, Max: 50},
			expected: true,
		},
		{
			name:     "degenerate_point",
			box:      BoxData{Min: 30, Q1: 30, Median: 30, Q3: 30, Max: 30},
			expected: true,
		},
		{
			name:     "invalid_min_above_q1",
			box:      BoxData{Min: 25, Q1: 20, Median: 30, Q3: 40, Max: 50},
			expected: false,
		},
		{
			name:     "invalid_median_below_q1",
			box:      BoxData{Min: 10, Q1: 20, Median: 15, Q3: 40, Max: 50},
			expected: false,
		},
		{
			name:     "invalid_median_above_q3",
			box:      BoxData{Min: 10, Q1: 20, Median: 45, Q3: 40, Max: 50},
			expected: false,
		},
		{
			name:     "invalid_q3_above_max",
			box:      BoxData{Min: 10, Q1: 20, Median: 30, Q3: 55, Max: 50},
			expected: false,
		},
		{
			name:     "invalid_null_values",
			box:      BoxData{Min: GetNullValue(), Q1: 20, Median: 30, Q3: 40, Max: 50},
			expected: false,
		},
		{
			name:     "invalid_nan_value",
			box:      BoxData{Min: 10, Q1: 20, Median: math.NaN(), Q3: 40, Max: 50},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, validateBoxData(tt.box))
		})
	}
}

func TestBoxSeriesListMethods(t *testing.T) {
	t.Parallel()

	data := makeBasicBoxData()
	series := BoxSeries{Data: data, Name: "Test Series"}
	seriesList := BoxSeriesList{series}

	assert.Equal(t, 1, seriesList.len())
	assert.Equal(t, "Test Series", seriesList.names()[0])
	assert.Len(t, series.Data, len(data))
	assert.Empty(t, string(seriesList.getSeriesSymbol(0)))

	// getValues returns Max and Min pairs plus valid outliers, driving the axis range
	values := series.getValues()
	require.Len(t, values, len(data)*2+2) // the third box carries two outliers
	assert.InDelta(t, data[0].Max, values[0], 0.0001)
	assert.InDelta(t, data[0].Min, values[1], 0.0001)
	assert.Contains(t, values, 100.0)
	assert.Contains(t, values, 5.0)

	// Test ToGenericSeriesList
	genericList := seriesList.ToGenericSeriesList()
	assert.Len(t, genericList, 1)
	assert.Equal(t, ChartTypeBox, genericList[0].Type)
	// box data is encoded as 5 values per category
	assert.Len(t, genericList[0].Values, len(data)*5)

	// extractors return null for invalid entries
	invalidSeries := BoxSeries{Data: []BoxData{
		data[0],
		{Min: GetNullValue(), Q1: 20, Median: 30, Q3: 40, Max: 50},
	}}
	extractors := []func() []float64{
		invalidSeries.ExtractMinValues,
		invalidSeries.ExtractQ1Values,
		invalidSeries.ExtractMedianValues,
		invalidSeries.ExtractQ3Values,
		invalidSeries.ExtractMaxValues,
	}
	for _, extract := range extractors {
		values := extract()
		require.Len(t, values, 2)
		assert.InDelta(t, GetNullValue(), values[1], 0.0001)
	}

	// invalid boxes encode as null placeholders maintaining structure
	invalidGeneric := BoxSeriesList{invalidSeries}.ToGenericSeriesList()
	null := GetNullValue()
	assert.Equal(t, []float64{null, null, null, null, null}, invalidGeneric[0].Values[5:])
}

func TestBoxSeriesGetValuesSkipsInvalid(t *testing.T) {
	t.Parallel()

	// an invalid box must contribute nothing to the range, even when its fields hold
	// extreme values, otherwise it stretches the y-axis while the box is never drawn
	series := BoxSeries{Data: []BoxData{
		{Min: 20, Q1: 40, Median: 55, Q3: 70, Max: 90},
		{Min: 5000, Q1: 40, Median: 55, Q3: 70, Max: 9000}, // Min above Q1
		{Min: 10, Q1: 20, Median: math.NaN(), Q3: 40, Max: 50},
	}}

	values := series.getValues()
	assert.Equal(t, []float64{90, 20}, values)
}

func TestBoxLabelFormatterSeriesIndex(t *testing.T) {
	t.Parallel()

	// the label formatter receives the series index so it can resolve the series name,
	// not the box index within the series
	var names []string
	opt := makeBasicBoxChartOption()
	opt.Legend.SeriesNames = []string{"Group A", "Group B"}
	opt.SeriesList = BoxSeriesList{
		{Data: makeBasicBoxData(), Name: "Group A"},
		{Data: makeBasicBoxData(), Name: "Group B"},
	}
	for i := range opt.SeriesList {
		opt.SeriesList[i].Label = SeriesLabel{
			Show: Ptr(true),
			LabelFormatter: func(index int, name string, val float64) (string, *LabelStyle) {
				names = append(names, name)
				return name, nil
			},
		}
	}

	p := NewPainter(PainterOptions{OutputFormat: ChartOutputPNG, Width: 800, Height: 600})
	require.NoError(t, p.BoxChart(opt))
	require.Len(t, names, 10) // 5 boxes per series
	assert.Equal(t, "Group A", names[0])
	assert.Equal(t, "Group A", names[4])
	assert.Equal(t, "Group B", names[5])
	assert.Equal(t, "Group B", names[9])
}

func TestRenderBoxChart(t *testing.T) {
	t.Parallel()

	opt := ChartOption{
		SeriesList: BoxSeriesList{{Data: makeBasicBoxData()}}.ToGenericSeriesList(),
		Title:      TitleOption{Text: "Distribution"},
		XAxis: XAxisOption{
			Labels: []string{"Jan", "Feb", "Mar", "Apr", "May"},
		},
		YAxis: []YAxisOption{
			{
				PreferNiceIntervals: Ptr(true),
			},
		},
		Legend: LegendOption{SeriesNames: []string{"Distribution"}},
	}

	painter, err := Render(opt, SVGOutputOptionFunc())
	require.NoError(t, err)
	data, err := painter.Bytes()
	require.NoError(t, err)
	assertTestdataSVG(t, data)
}

func TestGenericBoxShortValuesDegenerate(t *testing.T) {
	t.Parallel()

	// values not divisible by 5 fall back to one degenerate box per value
	genericList := NewSeriesListGeneric([][]float64{{10, 20}}, ChartTypeBox)
	reconstructed := filterSeriesList[BoxSeriesList](genericList, ChartTypeBox)
	require.Len(t, reconstructed, 1)
	assert.Equal(t, []BoxData{
		{Min: 10, Q1: 10, Median: 10, Q3: 10, Max: 10},
		{Min: 20, Q1: 20, Median: 20, Q3: 20, Max: 20},
	}, reconstructed[0].Data)
}

func TestGenericBoxMarksToMedian(t *testing.T) {
	t.Parallel()

	// generic series carry one MarkLine / MarkPoint pair, all marks default to the median
	// component, matching candlestick routing everything onto close
	genericList := GenericSeriesList{{
		Type:   ChartTypeBox,
		Values: []float64{20, 40, 55, 70, 90},
		MarkLine: SeriesMarkLine{Lines: []SeriesMark{
			{Type: SeriesMarkTypeMax}, {Type: SeriesMarkTypeAverage},
		}},
		MarkPoint: SeriesMarkPoint{Points: []SeriesMark{
			{Type: SeriesMarkTypeMin},
		}},
	}}

	reconstructed := filterSeriesList[BoxSeriesList](genericList, ChartTypeBox)
	require.Len(t, reconstructed, 1)
	series := reconstructed[0]
	assert.Equal(t,
		SeriesMarkList{{Type: SeriesMarkTypeMax}, {Type: SeriesMarkTypeAverage}}, series.MedianMarkLine.Lines)
	assert.Equal(t, SeriesMarkList{{Type: SeriesMarkTypeMin}}, series.MedianMarkPoint.Points)
	assert.Empty(t, series.MinMarkLine.Lines)
	assert.Empty(t, series.MaxMarkPoint.Points)
}

func TestBoxWidthClamped(t *testing.T) {
	t.Parallel()

	opt := makeBasicBoxChartOption()
	opt.Title = TitleOption{}
	opt.Legend.Show = Ptr(false)
	opt.BoxWidth = 1
	base := NewPainter(PainterOptions{OutputFormat: ChartOutputSVG, Width: 800, Height: 600})
	require.NoError(t, base.BoxChart(opt))
	expected, err := base.Bytes()
	require.NoError(t, err)

	opt.BoxWidth = 2
	over := NewPainter(PainterOptions{OutputFormat: ChartOutputSVG, Width: 800, Height: 600})
	require.NoError(t, over.BoxChart(opt))
	actual, err := over.Bytes()
	require.NoError(t, err)

	assert.Equal(t, string(expected), string(actual))
}

func TestNewBoxDataFromSamples(t *testing.T) {
	t.Parallel()

	t.Run("known_quantiles", func(t *testing.T) {
		box := NewBoxDataFromSamples([]float64{1, 2, 3, 4, 5})
		assert.InDelta(t, 1, box.Min, 0.0001)
		assert.InDelta(t, 2, box.Q1, 0.0001)
		assert.InDelta(t, 3, box.Median, 0.0001)
		assert.InDelta(t, 4, box.Q3, 0.0001)
		assert.InDelta(t, 5, box.Max, 0.0001)
		assert.Empty(t, box.Outliers)
	})

	t.Run("even_count_median", func(t *testing.T) {
		box := NewBoxDataFromSamples([]float64{1, 2, 3, 4})
		assert.InDelta(t, 1, box.Min, 0.0001)
		assert.InDelta(t, 1.75, box.Q1, 0.0001)
		assert.InDelta(t, 2.5, box.Median, 0.0001)
		assert.InDelta(t, 3.25, box.Q3, 0.0001)
		assert.InDelta(t, 4, box.Max, 0.0001)
	})

	t.Run("outlier_fence", func(t *testing.T) {
		// 100 lies far beyond the 1.5*IQR fence of the base population
		box := NewBoxDataFromSamples([]float64{10, 12, 11, 13, 12, 11, 14, 100})
		assert.InDelta(t, 10, box.Min, 0.0001)
		assert.InDelta(t, 14, box.Max, 0.0001)
		assert.Equal(t, []float64{100}, box.Outliers)
	})

	t.Run("unsorted_and_invalid_samples", func(t *testing.T) {
		box := NewBoxDataFromSamples([]float64{5, math.NaN(), 1, GetNullValue(), 3})
		assert.InDelta(t, 1, box.Min, 0.0001)
		assert.InDelta(t, 5, box.Max, 0.0001)
	})

	t.Run("empty_input", func(t *testing.T) {
		box := NewBoxDataFromSamples(nil)
		null := GetNullValue()
		assert.Equal(t, BoxData{Min: null, Q1: null, Median: null, Q3: null, Max: null}, box)
	})
}

func TestBoxTrendLineAlignmentSingleSeries(t *testing.T) {
	p := NewPainter(PainterOptions{OutputFormat: ChartOutputSVG, Width: 600, Height: 400})
	data := makeBasicBoxData()[:3]
	opt := BoxChartOption{
		Theme:   GetDefaultTheme(),
		Padding: NewBoxEqual(0),
		XAxis:   XAxisOption{Labels: []string{"A", "B", "C"}, Show: Ptr(false)},
		YAxis:   make([]YAxisOption, 1),
		SeriesList: BoxSeriesList{{
			Data: data,
			MedianTrendLine: []SeriesTrendLine{
				{Type: SeriesTrendTypeLinear, DashedLine: Ptr(true)},
			},
		}},
	}

	renderResult, err := defaultRender(p, defaultRenderOption{
		theme:          opt.Theme,
		padding:        opt.Padding,
		seriesList:     &opt.SeriesList,
		categoryAxis:   &opt.XAxis,
		valueAxis:      opt.YAxis,
		title:          opt.Title,
		legend:         &opt.Legend,
		valueFormatter: opt.ValueFormatter,
	})
	require.NoError(t, err)

	_, err = newBoxChart(p, opt).renderChart(renderResult)
	require.NoError(t, err)
	svgBytes, err := p.Bytes()
	require.NoError(t, err)

	paths := extractDashedPathXCoords(string(svgBytes))
	require.Len(t, paths, 1)
	expected := computeBoxCenters(renderResult, opt, 0)
	assert.Equal(t, expected, paths[0])
}

func TestBoxTrendLineAlignmentMultiSeries(t *testing.T) {
	p := NewPainter(PainterOptions{OutputFormat: ChartOutputSVG, Width: 600, Height: 400})
	data := makeBasicBoxData()[:3]
	opt := BoxChartOption{
		Theme:   GetDefaultTheme(),
		Padding: NewBoxEqual(0),
		XAxis:   XAxisOption{Labels: []string{"A", "B", "C"}, Show: Ptr(false)},
		YAxis:   make([]YAxisOption, 1),
		SeriesList: BoxSeriesList{
			{Data: data, MedianTrendLine: []SeriesTrendLine{{Type: SeriesTrendTypeLinear, DashedLine: Ptr(true)}}},
			{Data: data, MaxTrendLine: []SeriesTrendLine{{Type: SeriesTrendTypeLinear, DashedLine: Ptr(true)}}},
		},
	}

	renderResult, err := defaultRender(p, defaultRenderOption{
		theme:          opt.Theme,
		padding:        opt.Padding,
		seriesList:     &opt.SeriesList,
		categoryAxis:   &opt.XAxis,
		valueAxis:      opt.YAxis,
		title:          opt.Title,
		legend:         &opt.Legend,
		valueFormatter: opt.ValueFormatter,
	})
	require.NoError(t, err)

	_, err = newBoxChart(p, opt).renderChart(renderResult)
	require.NoError(t, err)
	svgBytes, err := p.Bytes()
	require.NoError(t, err)

	paths := extractDashedPathXCoords(string(svgBytes))
	require.Len(t, paths, 2)
	assert.Equal(t, computeBoxCenters(renderResult, opt, 0), paths[0])
	assert.Equal(t, computeBoxCenters(renderResult, opt, 1), paths[1])
}

// computeBoxCenters computes expected center positions (absolute) for series.
func computeBoxCenters(r *defaultRenderResult, opt BoxChartOption, seriesIndex int) []int {
	width := r.seriesPainter.Width()
	seriesCount := opt.SeriesList.len()
	maxDataCount := getSeriesMaxDataCount(opt.SeriesList)
	boxWidthRatio := opt.BoxWidth
	if boxWidthRatio <= 0 {
		boxWidthRatio = 0.8
	}
	groupBoxWidth := int(float64(width) * boxWidthRatio / float64(maxDataCount))
	if groupBoxWidth < 1 {
		groupBoxWidth = 1
	}
	boxWidthPerSeries := groupBoxWidth / seriesCount
	if boxWidthPerSeries < 1 {
		boxWidthPerSeries = 1
	}
	divideValues := r.categoryAxisRange.autoDivide()
	data := opt.SeriesList.getSeries(seriesIndex).(*BoxSeries).Data
	centers := make([]int, len(data))
	for j := range centers {
		if j >= len(divideValues) {
			continue
		}
		var sectionWidth int
		if j < len(divideValues)-1 {
			sectionWidth = divideValues[j+1] - divideValues[j]
		} else if j > 0 {
			sectionWidth = divideValues[j] - divideValues[j-1]
		} else {
			sectionWidth = width / maxDataCount
		}
		center, _ := glyphSlotMetrics(divideValues[j], sectionWidth,
			seriesCount, boxWidthPerSeries, opt.BoxMargin, seriesIndex)
		centers[j] = center + r.seriesPainter.box.Left
	}
	return centers
}
