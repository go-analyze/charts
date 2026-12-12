package charts

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/go-analyze/charts/chartdraw/drawing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertToArray(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []byte(`[1]`), convertToArray([]byte("1")))
	assert.Equal(t, []byte(`[1]`), convertToArray([]byte("[1]")))
}

func TestEChartsPosition(t *testing.T) {
	t.Parallel()

	var p EChartsPosition
	require.NoError(t, p.UnmarshalJSON([]byte("1")))
	assert.Equal(t, EChartsPosition("1"), p)
	require.NoError(t, p.UnmarshalJSON([]byte(`"left"`)))
	assert.Equal(t, EChartsPosition("left"), p)
	require.NoError(t, p.UnmarshalJSON([]byte("-10")))
	assert.Equal(t, EChartsPosition("-10"), p)
	require.NoError(t, p.UnmarshalJSON([]byte("1.5")))
	assert.Equal(t, EChartsPosition("1.5"), p)
	require.NoError(t, p.UnmarshalJSON([]byte("1e3")))
	assert.Equal(t, EChartsPosition("1e3"), p)

	p = EChartsPosition("top")
	require.NoError(t, p.UnmarshalJSON([]byte("null")))
	assert.Equal(t, EChartsPosition("top"), p) // null leaves the value untouched
}

func TestEChartsSeriesDataValue(t *testing.T) {
	t.Parallel()

	es := EChartsSeriesDataValue{}
	require.NoError(t, es.UnmarshalJSON([]byte(`[1, 2]`)))
	assert.Equal(t, EChartsSeriesDataValue{
		values: []float64{1, 2},
	}, es)
	assert.Equal(t, EChartsSeriesDataValue{values: []float64{1, 2}}, es)
	assert.InDelta(t, 1.0, es.First(), 0)

	require.NoError(t, es.UnmarshalJSON([]byte("1e3")))
	assert.Equal(t, EChartsSeriesDataValue{values: []float64{1000}}, es)

	require.NoError(t, es.UnmarshalJSON([]byte("null")))
	assert.Equal(t, EChartsSeriesDataValue{values: []float64{GetNullValue()}}, es)

	require.NoError(t, es.UnmarshalJSON([]byte(`"-"`)))
	assert.Equal(t, EChartsSeriesDataValue{values: []float64{GetNullValue()}}, es)

	require.NoError(t, es.UnmarshalJSON([]byte(`[1, null, "-", 2]`)))
	assert.Equal(t, EChartsSeriesDataValue{
		values: []float64{1, GetNullValue(), GetNullValue(), 2},
	}, es)

	require.NoError(t, es.UnmarshalJSON([]byte(`"foo"`)))
	assert.Empty(t, es.values) // bare labels have no numeric slot

	require.NoError(t, es.UnmarshalJSON([]byte(`["Mon", 120]`)))
	assert.Equal(t, EChartsSeriesDataValue{values: []float64{120}}, es)

	var empty EChartsSeriesDataValue
	assert.InDelta(t, GetNullValue(), empty.First(), 0)
}

func TestEChartsSeriesData(t *testing.T) {
	t.Parallel()

	es := EChartsSeriesData{}
	require.NoError(t, es.UnmarshalJSON([]byte("1.1")))
	assert.Equal(t, EChartsSeriesDataValue{
		values: []float64{1.1},
	}, es.Value)

	require.NoError(t, es.UnmarshalJSON([]byte(`{"value":200,"itemStyle":{"color":"#a90000"}}`)))
	assert.Equal(t, EChartsSeriesData{
		Value: EChartsSeriesDataValue{
			values: []float64{200.0},
		},
		ItemStyle: EChartStyle{
			Color: "#a90000",
		},
	}, es)

	es = EChartsSeriesData{}
	require.NoError(t, es.UnmarshalJSON([]byte("1e3")))
	assert.Equal(t, EChartsSeriesDataValue{values: []float64{1000}}, es.Value)

	require.NoError(t, es.UnmarshalJSON([]byte("null")))
	assert.Equal(t, EChartsSeriesDataValue{values: []float64{GetNullValue()}}, es.Value)

	require.NoError(t, es.UnmarshalJSON([]byte(`"-"`)))
	assert.Equal(t, EChartsSeriesDataValue{values: []float64{GetNullValue()}}, es.Value)

	require.NoError(t, es.UnmarshalJSON([]byte(`[1, 2]`)))
	assert.Equal(t, EChartsSeriesDataValue{values: []float64{1, 2}}, es.Value)

	require.NoError(t, es.UnmarshalJSON([]byte(`{"value":null,"name":"foo"}`)))
	assert.Equal(t, EChartsSeriesData{
		Name:  "foo",
		Value: EChartsSeriesDataValue{values: []float64{GetNullValue()}},
	}, es)
}

func TestEChartsXAxis(t *testing.T) {
	t.Parallel()

	ex := EChartsXAxis{}
	require.NoError(t, ex.UnmarshalJSON([]byte(`{"boundaryGap": true, "splitNumber": 5, "data": ["a", "b"], "type": "value"}`)))

	assert.Equal(t, EChartsXAxis{
		Data: []EChartsXAxisData{
			{
				BoundaryGap: Ptr(true),
				SplitNumber: 5,
				Data:        []string{"a", "b"},
				Type:        "value",
			},
		},
	}, ex)
}

func TestEChartsYAxis(t *testing.T) {
	t.Parallel()

	ey := EChartsYAxis{}
	require.NoError(t, ey.UnmarshalJSON([]byte(`{"type": "category", "data": ["a", "b"]}`)))

	assert.Equal(t, EChartsYAxis{
		Data: []EChartsYAxisData{
			{
				Type: "category",
				Data: []string{"a", "b"},
			},
		},
	}, ey)
}

func TestEChartsPadding(t *testing.T) {
	t.Parallel()

	eb := EChartsPadding{}

	require.NoError(t, eb.UnmarshalJSON([]byte(`1`)))
	assert.Equal(t, NewBoxEqual(1), eb.Box)

	require.NoError(t, eb.UnmarshalJSON([]byte(`[2, 3]`)))
	assert.Equal(t, Box{
		Left:   3,
		Top:    2,
		Right:  3,
		Bottom: 2,
		IsSet:  true,
	}, eb.Box)

	require.NoError(t, eb.UnmarshalJSON([]byte(`[4, 5, 6]`)))
	assert.Equal(t, Box{
		Left:   5,
		Top:    4,
		Right:  5,
		Bottom: 6,
		IsSet:  true,
	}, eb.Box)

	require.NoError(t, eb.UnmarshalJSON([]byte(`[4, 5, 6, 7]`)))
	assert.Equal(t, Box{
		Left:   7,
		Top:    4,
		Right:  5,
		Bottom: 6,
		IsSet:  true,
	}, eb.Box)
}

func TestEChartsMarkPoint(t *testing.T) {
	t.Parallel()

	// positional mark axes arrive as strings or numbers; both must decode since
	// the fields are parsed but not yet rendered
	_, chartOpt := mustParseEChartsOption(t,
		`{"series": [{"type": "line", "data": [1, 2], "markPoint": {"data": [{"xAxis": "Wed", "yAxis": 2}]}}]}`)
	require.Len(t, chartOpt.SeriesList, 1)

	emp := EChartsMarkPoint{
		SymbolSize: 30,
		Data: []EChartsMarkData{
			{
				Type: "test",
			},
		},
	}
	assert.Equal(t, SeriesMarkPoint{
		SymbolSize: 30,
		Points: []SeriesMark{
			{
				Type: "test",
			},
		},
	}, emp.ToSeriesMarkPoint())
}

func TestEChartsMarkLine(t *testing.T) {
	t.Parallel()

	eml := EChartsMarkLine{
		Data: []EChartsMarkData{
			{
				Type: "min",
			},
			{
				Type: "max",
			},
		},
	}
	assert.Equal(t, SeriesMarkLine{
		Lines: []SeriesMark{
			{
				Type: "min",
			},
			{
				Type: "max",
			},
		},
	}, eml.ToSeriesMarkLine())
}

func TestEChartsOption(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		option         string
		expectedValues []float64 // values of the first series, verified when set
	}{
		{
			option: `{
				"xAxis": {
					"type": "category",
					"data": [
						"Mon",
						"Tue",
						"Wed",
						"Thu",
						"Fri",
						"Sat",
						"Sun"
					]
				},
				"yAxis": {
					"type": "value"
				},
				"series": [
					{
						"data": [
							120,
							{
								"value": 200,
								"itemStyle": {
									"color": "#a90000"
								}
							},
							150,
							80,
							70,
							110,
							130
						],
						"type": "bar"
					}
				]
			}`,
		},
		{
			option: `{
				"title": {
					"text": "Referer of a Website",
					"subtext": "Fake Data",
					"left": "center"
				},
				"tooltip": {
					"trigger": "item"
				},
				"legend": {
					"orient": "vertical",
					"left": "left"
				},
				"series": [
					{
						"name": "Access From",
						"type": "pie",
						"radius": "50%",
						"data": [
							{
								"value": 1048,
								"name": "Search Engine"
							},
							{
								"value": 735,
								"name": "Direct"
							},
							{
								"value": 580,
								"name": "Email"
							},
							{
								"value": 484,
								"name": "Union Ads"
							},
							{
								"value": 300,
								"name": "Video Ads"
							}
						],
						"emphasis": {
							"itemStyle": {
								"shadowBlur": 10,
								"shadowOffsetX": 0,
								"shadowColor": "rgba(0, 0, 0, 0.5)"
							}
						}
					}
				]
			}`,
		},
		{
			option: `{
				"title": {
					"text": "Rainfall vs Evaporation",
					"subtext": "Fake Data"
				},
				"tooltip": {
					"trigger": "axis"
				},
				"legend": {
					"data": [
						"Rainfall",
						"Evaporation"
					]
				},
				"toolbox": {
					"show": true,
					"feature": {
						"dataView": {
							"show": true,
							"readOnly": false
						},
						"magicType": {
							"show": true,
							"type": [
								"line",
								"bar"
							]
						},
						"restore": {
							"show": true
						},
						"saveAsImage": {
							"show": true
						}
					}
				},
				"calculable": true,
				"xAxis": [
					{
						"type": "category",
						"data": [
							"Jan",
							"Feb",
							"Mar",
							"Apr",
							"May",
							"Jun",
							"Jul",
							"Aug",
							"Sep",
							"Oct",
							"Nov",
							"Dec"
						]
					}
				],
				"yAxis": [
					{
						"type": "value"
					}
				],
				"series": [
					{
						"name": "Rainfall",
						"type": "bar",
						"data": [
							2,
							4.9,
							7,
							23.2,
							25.6,
							76.7,
							135.6,
							162.2,
							32.6,
							20,
							6.4,
							3.3
						],
						"markPoint": {
							"data": [
								{
									"type": "max",
									"name": "Max"
								},
								{
									"type": "min",
									"name": "Min"
								}
							]
						},
						"markLine": {
							"data": [
								{
									"type": "average",
									"name": "Avg"
								}
							]
						}
					},
					{
						"name": "Evaporation",
						"type": "bar",
						"data": [
							2.6,
							5.9,
							9,
							26.4,
							28.7,
							70.7,
							175.6,
							182.2,
							48.7,
							18.8,
							6,
							2.3
						],
						"markPoint": {
							"data": [
								{
									"name": "Max",
									"value": 182.2,
									"xAxis": 7,
									"yAxis": 183
								},
								{
									"name": "Min",
									"value": 2.3,
									"xAxis": 11,
									"yAxis": 3
								}
							]
						},
						"markLine": {
							"data": [
								{
									"type": "average",
									"name": "Avg"
								}
							]
						}
					}
				]
			}`,
		},
		{
			name: "basic_bar_Chart",
			option: `{
				"xAxis": { "type": "category", "data": ["Mon", "Tue", "Wed"] },
				"yAxis": { "type": "value" },
				"series": [{ "data": [120, 200, 150], "type": "bar" }]
			}`,
		},
		{
			name: "basic_pie_chart",
			option: `{
				"title": { "text": "Website Traffic", "left": "center" },
				"series": [{ "name": "Source", "type": "pie", "data": [{ "value": 100, "name": "Google" }] }]
			}`,
		},
		{
			name: "numeric_title_position",
			option: `{
				"title": { "text": "Offset Title", "left": -10, "top": 20 },
				"xAxis": { "type": "category", "data": ["Mon", "Tue"] },
				"yAxis": { "type": "value" },
				"series": [{ "data": [120, 200], "type": "bar" }]
			}`,
		},
		{
			name: "null_and_exponent_data",
			option: `{
				"xAxis": { "type": "category", "data": ["Mon", "Tue", "Wed", "Thu"] },
				"yAxis": { "type": "value" },
				"series": [{ "data": [150, null, "-", 1e3], "type": "line" }]
			}`,
			expectedValues: []float64{150, GetNullValue(), GetNullValue(), 1000},
		},
	}

	for i, tt := range tests {
		name := strconv.Itoa(i)
		if tt.name != "" {
			name += tt.name
		}
		t.Run(name, func(t *testing.T) {
			opt := EChartsOption{}
			require.NoError(t, json.Unmarshal([]byte(tt.option), &opt))
			assert.NotEmpty(t, opt.Series)
			chartOpt, err := opt.ToOption()
			require.NoError(t, err)
			seriesList := chartOpt.SeriesList
			assert.NotEmpty(t, seriesList)
			if tt.expectedValues != nil {
				assert.Equal(t, tt.expectedValues, seriesList[0].Values)
			}

			if len(opt.XAxis.Data) > 0 {
				assert.NotEmpty(t, opt.XAxis.Data[0].Data)
				assert.NotEmpty(t, opt.XAxis.Data[0].Type)
			}
		})
	}
}

func TestEChartsAxisOrientation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		option        string
		expectedType  string // resulting type of the first series when no error is expected
		errorContains string // expected message substring when an error is expected
	}{
		{
			name: "canonical_horizontal",
			option: `{"xAxis": {"type": "value"}, "yAxis": {"type": "category", "data": ["A"]},
					"series": [{"type": "bar", "data": [10]}]}`,
			expectedType: ChartTypeHorizontalBar,
		},
		{
			name:         "violin_flips_horizontal",
			option:       `{"xAxis": {"type": "value"}, "yAxis": {"type": "category", "data": ["A"]}, "series": [{"type": "violin", "data": [[1, 3]]}]}`,
			expectedType: ChartTypeHorizontalViolin,
		},
		{
			name:         "types_omitted_vertical",
			option:       `{"xAxis": {"data": ["Mon", "Tue"]}, "series": [{"type": "bar", "data": [1, 2]}]}`,
			expectedType: ChartTypeBar,
		},
		{
			name:         "explicit_vertical",
			option:       `{"xAxis": {"type": "category", "data": ["Mon"]}, "yAxis": {"type": "value"}, "series": [{"type": "bar", "data": [1]}]}`,
			expectedType: ChartTypeBar,
		},
		{
			name:         "only_x_value_typed",
			option:       `{"xAxis": {"type": "value"}, "series": [{"type": "bar", "data": [1, 2]}]}`,
			expectedType: ChartTypeHorizontalBar,
		},
		{
			name:         "only_y_category_typed",
			option:       `{"yAxis": {"type": "category", "data": ["A"]}, "series": [{"type": "bar", "data": [1]}]}`,
			expectedType: ChartTypeHorizontalBar,
		},
		{
			name:         "y_category_wins_over_untyped_x",
			option:       `{"xAxis": {"data": ["Mon"]}, "yAxis": {"type": "category", "data": ["A"]}, "series": [{"type": "bar", "data": [1]}]}`,
			expectedType: ChartTypeHorizontalBar,
		},
		{
			name: "dual_value_yaxis_stays_vertical",
			option: `{"xAxis": {"type": "category", "data": ["Jan", "Feb"]},
				"yAxis": [{"type": "value"}, {"type": "value"}],
				"series": [{"type": "bar", "yAxisIndex": 0, "data": [1, 2]}, {"type": "line", "yAxisIndex": 1, "data": [3, 4]}]}`,
			expectedType: ChartTypeBar,
		},
		{
			name:         "time_axis_category_like",
			option:       `{"xAxis": {"type": "time"}, "yAxis": {"type": "value"}, "series": [{"type": "bar", "data": [1]}]}`,
			expectedType: ChartTypeBar,
		},
		{
			name:         "log_axis_category_like",
			option:       `{"xAxis": {"type": "log"}, "yAxis": {"type": "value"}, "series": [{"type": "bar", "data": [1]}]}`,
			expectedType: ChartTypeBar,
		},
		{
			name:         "secondary_x_axis_ignored",
			option:       `{"xAxis": [{"type": "category", "data": ["Mon"]}, {"type": "value"}], "series": [{"type": "bar", "data": [1]}]}`,
			expectedType: ChartTypeBar,
		},
		{
			name:          "both_category_typed",
			option:        `{"xAxis": {"type": "category"}, "yAxis": {"type": "category", "data": ["A"]}, "series": [{"type": "bar", "data": [1]}]}`,
			errorContains: `xAxis.type "category" with yAxis.type "category"`,
		},
		{
			name:          "both_value_typed",
			option:        `{"xAxis": {"type": "value"}, "yAxis": {"type": "value"}, "series": [{"type": "bar", "data": [1]}]}`,
			errorContains: `xAxis.type "value" with yAxis.type "value"`,
		},
		{
			name:          "time_conflicts_with_category",
			option:        `{"xAxis": {"type": "time"}, "yAxis": {"type": "category", "data": ["A"]}, "series": [{"type": "violin", "data": [[1, 2]]}]}`,
			errorContains: `xAxis.type "time" with yAxis.type "category"`,
		},
		{
			name:         "line_unvalidated",
			option:       `{"xAxis": {"type": "value"}, "yAxis": {"type": "value"}, "series": [{"type": "line", "data": [[1, 2], [3, 4]]}]}`,
			expectedType: ChartTypeLine,
		},
		{
			name:         "dialect_type_wins",
			option:       `{"xAxis": {"type": "value"}, "yAxis": {"type": "value"}, "series": [{"type": "horizontalBar", "data": [1]}]}`,
			expectedType: ChartTypeHorizontalBar,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eChartsOpt := EChartsOption{}
			require.NoError(t, json.Unmarshal([]byte(tt.option), &eChartsOpt))
			chartOpt, err := eChartsOpt.ToOption()
			if tt.errorContains != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorContains)
				return
			}
			require.NoError(t, err)
			require.NotEmpty(t, chartOpt.SeriesList)
			assert.Equal(t, tt.expectedType, chartOpt.SeriesList[0].Type)
		})
	}
}

func TestEChartsSeriesList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name             string
		option           string
		equivalentOption string // same option with series as an array, asserted equal when set
		expectedCount    int
	}{
		{
			name:             "single_object",
			option:           `{"series": {"type": "bar", "name": "S1", "data": [1, 2]}}`,
			equivalentOption: `{"series": [{"type": "bar", "name": "S1", "data": [1, 2]}]}`,
			expectedCount:    1,
		},
		{
			name:             "array_of_objects",
			option:           `{"series": [{"type": "bar", "name": "S1", "data": [1]}, {"type": "line", "name": "S2", "data": [2]}]}`,
			equivalentOption: `{"series": [{"type": "bar", "name": "S1", "data": [1]}, {"type": "line", "name": "S2", "data": [2]}]}`,
			expectedCount:    2,
		},
		{
			name:             "empty_array",
			option:           `{"series": []}`,
			equivalentOption: `{"series": []}`,
			expectedCount:    0,
		},
		{
			name:          "null_ignored",
			option:        `{"series": null}`,
			expectedCount: 0,
		},
		{
			name: "single_object_with_children",
			option: `{
				"series": {"type": "bar", "name": "S1", "data": [1, 2]},
				"children": [
					{"series": [{"type": "line", "name": "C1", "data": [3]}]},
					{"series": {"type": "pie", "name": "C2", "data": [{"value": 5, "name": "a"}]}}
				]
			}`,
			expectedCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opt := EChartsOption{}
			require.NoError(t, json.Unmarshal([]byte(tt.option), &opt))
			assert.Len(t, opt.Series, tt.expectedCount)
			for _, child := range opt.Children {
				assert.Len(t, child.Series, 1)
			}
			if tt.equivalentOption != "" {
				equivalent := EChartsOption{}
				require.NoError(t, json.Unmarshal([]byte(tt.equivalentOption), &equivalent))
				assert.Equal(t, equivalent.Series, opt.Series)
			}
			_, err := opt.ToOption()
			require.NoError(t, err)
		})
	}
}

// mustParseEChartsOption unmarshals the option JSON and converts it, failing the test on error.
func mustParseEChartsOption(t *testing.T, option string) (EChartsOption, ChartOption) {
	t.Helper()
	eChartsOpt := EChartsOption{}
	require.NoError(t, json.Unmarshal([]byte(option), &eChartsOpt))
	chartOpt, err := eChartsOpt.ToOption()
	require.NoError(t, err)
	return eChartsOpt, chartOpt
}

func TestEChartsLabeledDataTuples(t *testing.T) {
	t.Parallel()

	// [label, value] tuples carry category names with no numeric slot; they
	// must decode with the label skipped instead of failing the whole option
	_, chartOpt := mustParseEChartsOption(t,
		`{"series": [{"type": "line", "data": [["Mon", 120], ["Tue", 200], ["Wed", 150]]}]}`)
	require.Len(t, chartOpt.SeriesList, 1)
	require.Len(t, chartOpt.SeriesList[0].Values, 3)
	assert.InDelta(t, 120.0, chartOpt.SeriesList[0].Values[0], 0)
	assert.InDelta(t, 200.0, chartOpt.SeriesList[0].Values[1], 0)
}

func TestEChartsSeriesStack(t *testing.T) {
	t.Parallel()

	t.Run("stacked_sets_chart_flag", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [
			{"type": "bar", "stack": "total", "data": [1, 2]},
			{"type": "bar", "stack": "total", "data": [3, 4]}
		]}`)
		assert.True(t, flagIs(true, chartOpt.StackSeries))
		assert.Len(t, chartOpt.SeriesList, 2)
	})

	t.Run("mixed_stack_errors", func(t *testing.T) {
		eChartsOpt := EChartsOption{}
		require.NoError(t, json.Unmarshal([]byte(`{"series": [
			{"type": "bar", "stack": "total", "data": [1, 2]},
			{"type": "bar", "data": [3, 4]}
		]}`), &eChartsOpt))
		_, err := eChartsOpt.ToOption()
		assert.Error(t, err)
	})

	t.Run("multiple_groups_error", func(t *testing.T) {
		eChartsOpt := EChartsOption{}
		require.NoError(t, json.Unmarshal([]byte(`{"series": [
			{"type": "bar", "stack": "a", "data": [1, 2]},
			{"type": "bar", "stack": "b", "data": [3, 4]}
		]}`), &eChartsOpt))
		_, err := eChartsOpt.ToOption()
		assert.Error(t, err)
	})

	t.Run("non_stackable_types_ignored", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [
			{"type": "bar", "stack": "total", "data": [1, 2]},
			{"type": "radar", "data": [{"value": [1, 2, 3], "name": "r"}]}
		]}`)
		assert.True(t, flagIs(true, chartOpt.StackSeries))
	})
}

func TestEChartsCandlestickMultiValue(t *testing.T) {
	t.Parallel()

	t.Run("reorders_to_ohlc", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "candlestick", "data": [[100, 110, 95, 105], [102, 115, 98, 108]]}]}`)
		reconstructed := filterSeriesList[CandlestickSeriesList](chartOpt.SeriesList, ChartTypeCandlestick)
		require.Len(t, reconstructed, 1)
		assert.Equal(t, []OHLCData{
			{Open: 100, High: 105, Low: 95, Close: 110},
			{Open: 102, High: 108, Low: 98, Close: 115},
		}, reconstructed[0].Data)
	})

	t.Run("single_values_flat_candles", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "candlestick", "data": [100, 102]}]}`)
		reconstructed := filterSeriesList[CandlestickSeriesList](chartOpt.SeriesList, ChartTypeCandlestick)
		require.Len(t, reconstructed, 1)
		assert.Equal(t, []OHLCData{
			{Open: 100, High: 100, Low: 100, Close: 100},
			{Open: 102, High: 102, Low: 102, Close: 102},
		}, reconstructed[0].Data)
	})

	t.Run("null_item_null_candle", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "candlestick", "data": [[100, 110, 95, 105], null]}]}`)
		reconstructed := filterSeriesList[CandlestickSeriesList](chartOpt.SeriesList, ChartTypeCandlestick)
		require.Len(t, reconstructed, 1)
		null := GetNullValue()
		assert.Equal(t, []OHLCData{
			{Open: 100, High: 105, Low: 95, Close: 110},
			{Open: null, High: null, Low: null, Close: null},
		}, reconstructed[0].Data)
	})

	t.Run("yaxis_and_marks_flow", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [{
			"type": "candlestick", "yAxisIndex": 1,
			"markPoint": {"data": [{"type": "max"}]},
			"markLine": {"data": [{"type": "min"}]},
			"data": [[100, 110, 95, 105]]}]}`)
		reconstructed := filterSeriesList[CandlestickSeriesList](chartOpt.SeriesList, ChartTypeCandlestick)
		require.Len(t, reconstructed, 1)
		assert.Equal(t, 1, reconstructed[0].YAxisIndex)
		assert.Equal(t, SeriesMarkList{{Type: "max"}}, reconstructed[0].CloseMarkPoint.Points)
		assert.Equal(t, SeriesMarkList{{Type: "min"}}, reconstructed[0].CloseMarkLine.Lines)
	})
}

func TestEChartsViolinMultiValue(t *testing.T) {
	t.Parallel()

	t.Run("flattens_extent_pairs", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "violin", "data": [[1.2, 3.4], [5.6, 7.8]]}]}`)
		reconstructed := filterSeriesList[ViolinSeriesList](chartOpt.SeriesList, ChartTypeViolin)
		require.Len(t, reconstructed, 1)
		assert.Equal(t, [][2]float64{{1.2, 3.4}, {5.6, 7.8}}, reconstructed[0].Data)
	})

	t.Run("flat_scalars_degenerate", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "violin", "data": [1.2, 3.4, 5.6, 7.8]}]}`)
		reconstructed := filterSeriesList[ViolinSeriesList](chartOpt.SeriesList, ChartTypeViolin)
		require.Len(t, reconstructed, 1)
		// each scalar is its own category, so each becomes a degenerate extent
		assert.Equal(t, [][2]float64{{1.2, 1.2}, {3.4, 3.4}, {5.6, 5.6}, {7.8, 7.8}}, reconstructed[0].Data)
	})

	t.Run("single_value_degenerate", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "violin", "data": [[1, 2], [3]]}]}`)
		reconstructed := filterSeriesList[ViolinSeriesList](chartOpt.SeriesList, ChartTypeViolin)
		require.Len(t, reconstructed, 1)
		assert.Equal(t, [][2]float64{{1, 2}, {3, 3}}, reconstructed[0].Data)
	})

	t.Run("null_item_null_extent", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "violin", "data": [[1, 2], null, [3, 4]]}]}`)
		reconstructed := filterSeriesList[ViolinSeriesList](chartOpt.SeriesList, ChartTypeViolin)
		require.Len(t, reconstructed, 1)
		null := GetNullValue()
		assert.Equal(t, [][2]float64{{1, 2}, {null, null}, {3, 4}}, reconstructed[0].Data)
	})
}

func TestEChartsBoxplotMultiValue(t *testing.T) {
	t.Parallel()

	t.Run("keeps_tuple_order", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "boxplot", "data": [[10, 20, 30, 40, 50], [12, 22, 32, 42, 52]]}]}`)
		reconstructed := filterSeriesList[BoxSeriesList](chartOpt.SeriesList, ChartTypeBox)
		require.Len(t, reconstructed, 1)
		// ECharts [min, Q1, median, Q3, max] matches the internal field order directly
		assert.Equal(t, []BoxData{
			{Min: 10, Q1: 20, Median: 30, Q3: 40, Max: 50},
			{Min: 12, Q1: 22, Median: 32, Q3: 42, Max: 52},
		}, reconstructed[0].Data)
	})

	t.Run("flat_scalars_degenerate", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "boxplot", "data": [10, 20]}]}`)
		reconstructed := filterSeriesList[BoxSeriesList](chartOpt.SeriesList, ChartTypeBox)
		require.Len(t, reconstructed, 1)
		assert.Equal(t, []BoxData{
			{Min: 10, Q1: 10, Median: 10, Q3: 10, Max: 10},
			{Min: 20, Q1: 20, Median: 20, Q3: 20, Max: 20},
		}, reconstructed[0].Data)
	})

	t.Run("null_item_null_box", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "boxplot", "data": [[10, 20, 30, 40, 50], null]}]}`)
		reconstructed := filterSeriesList[BoxSeriesList](chartOpt.SeriesList, ChartTypeBox)
		require.Len(t, reconstructed, 1)
		null := GetNullValue()
		assert.Equal(t, []BoxData{
			{Min: 10, Q1: 20, Median: 30, Q3: 40, Max: 50},
			{Min: null, Q1: null, Median: null, Q3: null, Max: null},
		}, reconstructed[0].Data)
	})

	t.Run("yaxis_and_marks_flow", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [{
			"type": "boxplot", "yAxisIndex": 1,
			"markPoint": {"data": [{"type": "max"}]},
			"markLine": {"data": [{"type": "min"}]},
			"label": {"show": true},
			"data": [[10, 20, 30, 40, 50]]}]}`)
		reconstructed := filterSeriesList[BoxSeriesList](chartOpt.SeriesList, ChartTypeBox)
		require.Len(t, reconstructed, 1)
		assert.Equal(t, 1, reconstructed[0].YAxisIndex)
		// all marks default to the median component, matching candlestick close routing
		assert.Equal(t, SeriesMarkList{{Type: "max"}}, reconstructed[0].MedianMarkPoint.Points)
		assert.Equal(t, SeriesMarkList{{Type: "min"}}, reconstructed[0].MedianMarkLine.Lines)
		require.NotNil(t, reconstructed[0].Label.Show)
	})
}

func TestEChartsSeriesSymbols(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		option        string
		expectedShape SymbolShape
		expectedSize  float64
	}{
		{
			name: "first_defined_wins",
			option: `{"series": [
				{"type": "line", "data": [1, 2], "symbol": "circle"},
				{"type": "line", "data": [3, 4], "symbol": "rect", "symbolSize": 6}
			]}`,
			expectedShape: SymbolCircle,
			expectedSize:  6,
		},
		{
			name:          "rect_maps_to_square",
			option:        `{"series": [{"type": "line", "data": [1, 2], "symbol": "roundRect"}]}`,
			expectedShape: SymbolSquare,
		},
		{
			name:          "unsupported_falls_to_square",
			option:        `{"series": [{"type": "line", "data": [1, 2], "symbol": "triangle"}]}`,
			expectedShape: SymbolSquare,
		},
		{
			name:          "none_disables_symbols",
			option:        `{"series": [{"type": "line", "data": [1, 2], "symbol": "none"}]}`,
			expectedShape: SymbolNone,
		},
		{
			name:          "unset_keeps_default",
			option:        `{"series": [{"type": "line", "data": [1, 2]}]}`,
			expectedShape: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, chartOpt := mustParseEChartsOption(t, tt.option)
			assert.Equal(t, tt.expectedShape, chartOpt.Symbol.Shape)
			assert.InDelta(t, tt.expectedSize, chartOpt.Symbol.Size, 0)
		})
	}
}

func TestEChartsSeriesStrokeAndFill(t *testing.T) {
	t.Parallel()

	t.Run("line_width_first_wins", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [
			{"type": "line", "data": [1, 2], "lineStyle": {"width": 3}},
			{"type": "line", "data": [3, 4], "lineStyle": {"width": 5}}
		]}`)
		assert.InDelta(t, 3.0, chartOpt.LineStrokeWidth, 0)
	})

	t.Run("area_style_enables_fill", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "line", "data": [1, 2], "areaStyle": {}}]}`)
		require.NotNil(t, chartOpt.FillArea)
		assert.True(t, *chartOpt.FillArea)
		assert.Zero(t, chartOpt.FillOpacity)
	})

	t.Run("area_opacity_scales_alpha", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "line", "data": [1, 2], "areaStyle": {"opacity": 0.5}}]}`)
		assert.Equal(t, uint8(128), chartOpt.FillOpacity)
	})

	t.Run("fill_area_first_wins", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [
			{"type": "line", "data": [1, 2]},
			{"type": "line", "data": [3, 4], "areaStyle": {"opacity": 0.25}}
		]}`)
		require.NotNil(t, chartOpt.FillArea)
		assert.True(t, *chartOpt.FillArea)
		assert.Equal(t, uint8(64), chartOpt.FillOpacity)
	})
}

func TestEChartsSeriesBarSizing(t *testing.T) {
	t.Parallel()

	t.Run("bar_width_percent", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "bar", "data": [1, 2], "barWidth": "35%"}]}`)
		assert.InDelta(t, 0.35, chartOpt.BarSize, 0)
		assert.Nil(t, chartOpt.BarMargin)
	})

	t.Run("bar_gap_percent", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "bar", "data": [1, 2], "barGap": "30%"}]}`)
		require.NotNil(t, chartOpt.BarMargin)
		assert.InDelta(t, 0.30, *chartOpt.BarMargin, 0)
	})

	t.Run("absolute_sizes_ignored", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "bar", "data": [1, 2], "barWidth": "30", "barGap": "8", "barCategoryGap": "20%"}]}`)
		assert.Zero(t, chartOpt.BarSize)
		assert.Nil(t, chartOpt.BarMargin)
	})

	t.Run("numeric_sizes_decode_and_ignore", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "bar", "data": [1, 2], "barWidth": 40, "barGap": 8}]}`)
		assert.Zero(t, chartOpt.BarSize)
		assert.Nil(t, chartOpt.BarMargin)
	})

	t.Run("bar_width_sets_candle_width", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "candlestick", "data": [[100, 110, 95, 105]], "barWidth": "40%"}]}`)
		assert.InDelta(t, 0.40, chartOpt.BarSize, 0)
	})
}

func TestEChartsSeriesSmooth(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		option          string
		expectedTension float64
	}{
		{
			name:            "boolean_selects_default",
			option:          `{"series": [{"type": "line", "data": [1, 2], "smooth": true}]}`,
			expectedTension: 0.5,
		},
		{
			name:            "numeric_maps_directly",
			option:          `{"series": [{"type": "line", "data": [1, 2], "smooth": 0.8}]}`,
			expectedTension: 0.8,
		},
		{
			name:            "false_stays_disabled",
			option:          `{"series": [{"type": "line", "data": [1, 2], "smooth": false}]}`,
			expectedTension: 0,
		},
		{
			name:            "first_defined_wins",
			option:          `{"series": [{"type": "line", "data": [1, 2], "smooth": false}, {"type": "line", "data": [3, 4], "smooth": true}]}`,
			expectedTension: 0,
		},
		{
			name:            "values_clamp_to_one",
			option:          `{"series": [{"type": "line", "data": [1, 2], "smooth": 1.5}]}`,
			expectedTension: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, chartOpt := mustParseEChartsOption(t, tt.option)
			assert.InDelta(t, tt.expectedTension, chartOpt.StrokeSmoothingTension, 0)
		})
	}
}

func TestApplySeriesItemStyles(t *testing.T) {
	t.Parallel()

	theme := GetDefaultTheme()

	t.Run("unset_keeps_theme", func(t *testing.T) {
		palette := EChartsSeriesList{
			{Type: ChartTypeBar, Data: []EChartsSeriesData{{}}},
		}.applySeriesItemStyles(theme)
		assert.Equal(t, theme.GetSeriesColor(0), palette.GetSeriesColor(0))
	})

	t.Run("color_overrides_slot", func(t *testing.T) {
		palette := EChartsSeriesList{
			{Type: ChartTypeBar, ItemStyle: EChartStyle{Color: "#ff0000"}},
		}.applySeriesItemStyles(theme)
		assert.Equal(t, ParseColor("#ff0000"), palette.GetSeriesColor(0))
	})

	t.Run("opacity_scales_alpha", func(t *testing.T) {
		palette := EChartsSeriesList{
			{Type: ChartTypeBar, ItemStyle: EChartStyle{Opacity: Ptr(0.5)}},
		}.applySeriesItemStyles(theme)
		assert.Equal(t,
			theme.GetSeriesColor(0).WithAlpha(drawing.ColorChannelFromFloat(0.5)),
			palette.GetSeriesColor(0))
	})

	t.Run("invalid_color_falls_back", func(t *testing.T) {
		palette := EChartsSeriesList{
			{Type: ChartTypeBar, ItemStyle: EChartStyle{Color: "#zz"}},
		}.applySeriesItemStyles(theme)
		assert.Equal(t, theme.GetSeriesColor(0), palette.GetSeriesColor(0))
	})

	t.Run("expanding_types_align_slots", func(t *testing.T) {
		palette := EChartsSeriesList{
			{Type: ChartTypePie, ItemStyle: EChartStyle{Color: "#ff0000"}, Data: []EChartsSeriesData{{}, {}}},
			{Type: ChartTypeBar, ItemStyle: EChartStyle{Color: "#00ff00"}},
		}.applySeriesItemStyles(theme)
		assert.Equal(t, theme.GetSeriesColor(0), palette.GetSeriesColor(0))
		assert.Equal(t, theme.GetSeriesColor(1), palette.GetSeriesColor(1))
		assert.Equal(t, ParseColor("#00ff00"), palette.GetSeriesColor(2))
	})
}

func TestEChartsSeriesItemStyle(t *testing.T) {
	t.Parallel()

	baseTheme := GetDefaultTheme()

	t.Run("color_opacity_and_fallback", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [
			{"type": "bar", "data": [1, 2], "itemStyle": {"color": "#ff0000"}},
			{"type": "line", "data": [3, 4], "itemStyle": {"opacity": 0.5}},
			{"type": "bar", "data": [5, 6]}
		]}`)
		assert.Equal(t, ParseColor("#ff0000"), chartOpt.Theme.GetSeriesColor(0))
		assert.Equal(t,
			baseTheme.GetSeriesColor(1).WithAlpha(drawing.ColorChannelFromFloat(0.5)),
			chartOpt.Theme.GetSeriesColor(1))
		assert.Equal(t, baseTheme.GetSeriesColor(2), chartOpt.Theme.GetSeriesColor(2))
	})

	t.Run("no_item_style_keeps_theme", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "bar", "data": [1, 2]}]}`)
		assert.Equal(t, baseTheme.GetSeriesColor(0), chartOpt.Theme.GetSeriesColor(0))
	})

	t.Run("pie_item_style_not_preserved", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [
			{"type": "pie", "itemStyle": {"color": "#ff0000"},
				"data": [{"value": 1, "name": "a"}, {"value": 2, "name": "b"}]}
		]}`)
		require.Len(t, chartOpt.SeriesList, 2)
		assert.Equal(t, baseTheme.GetSeriesColor(0), chartOpt.Theme.GetSeriesColor(0))
	})
}

func TestEChartsSeriesDoughnut(t *testing.T) {
	t.Parallel()

	t.Run("expands_data_items", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "doughnut", "data": [
				{"value": 10, "name": "a"},
				{"value": 20, "name": "b"}
			]}]}`)
		require.Len(t, chartOpt.SeriesList, 2)
		assert.Equal(t, ChartTypeDoughnut, chartOpt.SeriesList[0].Type)
		assert.Equal(t, "a", chartOpt.SeriesList[0].Name)
		assert.Equal(t, []float64{10}, chartOpt.SeriesList[0].Values)
		assert.Equal(t, "b", chartOpt.SeriesList[1].Name)
		assert.True(t, flagIs(true, chartOpt.SeriesList[0].Label.Show))
	})

	t.Run("radius_single_value", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "doughnut", "radius": "55%", "data": [{"value": 10, "name": "a"}]}]}`)
		assert.Equal(t, "55%", chartOpt.Radius)
		assert.Empty(t, chartOpt.RadiusCenter)
	})

	t.Run("radius_numeric_value", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "doughnut", "radius": 60, "data": [{"value": 10, "name": "a"}]}]}`)
		assert.Equal(t, "60", chartOpt.Radius)
	})

	t.Run("radius_inner_outer_pair", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"series": [{"type": "doughnut", "radius": ["40%", "70%"], "data": [{"value": 10, "name": "a"}]}]}`)
		assert.Equal(t, "70%", chartOpt.Radius)
		assert.Equal(t, "40%", chartOpt.RadiusCenter)
		assert.Equal(t, "70%", chartOpt.SeriesList[0].Radius)
	})
}

func TestEChartsAxisEnrichment(t *testing.T) {
	t.Parallel()

	t.Run("axis_names_and_styles", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"xAxis": {
				"type": "category", "data": ["a", "b"],
				"name": "XTitle", "nameTextStyle": {"color": "#ff0000", "fontSize": 14}
			},
			"yAxis": [{"name": "YTitle", "nameTextStyle": {"color": "#00ff00", "fontSize": 12}}],
			"series": [{"type": "bar", "data": [1, 2]}]}`)
		assert.Equal(t, "XTitle", chartOpt.XAxis.Title)
		assert.Equal(t, ParseColor("#ff0000"), chartOpt.XAxis.TitleFontStyle.FontColor)
		assert.InDelta(t, 14.0, chartOpt.XAxis.TitleFontStyle.FontSize, 0)
		require.NotEmpty(t, chartOpt.YAxis)
		assert.Equal(t, "YTitle", chartOpt.YAxis[0].Title)
		assert.Equal(t, ParseColor("#00ff00"), chartOpt.YAxis[0].TitleFontStyle.FontColor)
		assert.InDelta(t, 12.0, chartOpt.YAxis[0].TitleFontStyle.FontSize, 0)
	})

	t.Run("label_rotation_and_offsets", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"xAxis": {
				"type": "category", "data": ["a", "b"],
				"axisLabel": {"rotate": 30, "margin": 4}
			},
			"yAxis": [{"axisLabel": {"rotate": 45, "margin": 8, "interval": 2}, "splitNumber": 6}],
			"series": [{"type": "bar", "data": [1, 2]}]}`)
		assert.InDelta(t, DegreesToRadians(30), chartOpt.XAxis.LabelRotation, 0)
		assert.Equal(t, OffsetInt{Top: 4}, chartOpt.XAxis.LabelOffset)
		require.NotEmpty(t, chartOpt.YAxis)
		assert.InDelta(t, DegreesToRadians(45), chartOpt.YAxis[0].LabelRotation, 0)
		assert.Equal(t, OffsetInt{Left: -8}, chartOpt.YAxis[0].LabelOffset)
		assert.Equal(t, 2, chartOpt.YAxis[0].LabelSkipCount)
		assert.Equal(t, 6, chartOpt.YAxis[0].LabelCount)
	})

	t.Run("split_line_default_shown", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"yAxis": [{"type": "value"}], "series": [{"type": "bar", "data": [1, 2]}]}`)
		require.NotEmpty(t, chartOpt.YAxis)
		require.NotNil(t, chartOpt.YAxis[0].SplitLineShow)
		assert.True(t, *chartOpt.YAxis[0].SplitLineShow)
	})

	t.Run("split_line_explicit_hidden", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"yAxis": [{"splitLine": {"show": false}}], "series": [{"type": "bar", "data": [1, 2]}]}`)
		require.NotEmpty(t, chartOpt.YAxis)
		require.NotNil(t, chartOpt.YAxis[0].SplitLineShow)
		assert.False(t, *chartOpt.YAxis[0].SplitLineShow)
	})

	t.Run("yaxis_position", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"yAxis": [{"position": "right"}, {"position": "diagonal"}], "series": [{"type": "bar", "data": [1, 2]}]}`)
		require.Len(t, chartOpt.YAxis, 2)
		assert.Equal(t, PositionRight, chartOpt.YAxis[0].Position)
		assert.Empty(t, chartOpt.YAxis[1].Position)
	})

	t.Run("yaxis_margin_right_position", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t,
			`{"yAxis": [{"position": "right", "axisLabel": {"margin": 8}}], "series": [{"type": "bar", "data": [1, 2]}]}`)
		require.NotEmpty(t, chartOpt.YAxis)
		assert.Equal(t, OffsetInt{Left: 8}, chartOpt.YAxis[0].LabelOffset)
	})
}

func TestEChartsLabelFormatter(t *testing.T) {
	t.Parallel()

	t.Run("template_tokens", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [{
				"type": "bar", "name": "S", "data": [{"value": 10, "name": "a"}, {"value": 30, "name": "b"}],
				"label": {"show": true, "formatter": "{a}/{b}: {c}"}
			}]}`)
		require.Len(t, chartOpt.SeriesList, 1)
		require.NotNil(t, chartOpt.SeriesList[0].Label.LabelFormatter)
		text, _ := chartOpt.SeriesList[0].Label.LabelFormatter(0, "S", 10)
		assert.Equal(t, "S/S: 10", text)
	})

	t.Run("null_value_hidden", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [{
				"type": "bar", "name": "S", "data": [10], "label": {"formatter": "{c}"}
			}]}`)
		require.Len(t, chartOpt.SeriesList, 1)
		require.NotNil(t, chartOpt.SeriesList[0].Label.LabelFormatter)
		text, _ := chartOpt.SeriesList[0].Label.LabelFormatter(0, "S", GetNullValue())
		assert.Empty(t, text)
	})

	t.Run("percent_token", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [{
				"type": "pie", "data": [{"value": 10, "name": "a"}, {"value": 30, "name": "b"}],
				"label": {"formatter": "{d}%"}
			}]}`)
		require.Len(t, chartOpt.SeriesList, 2)
		require.NotNil(t, chartOpt.SeriesList[0].Label.LabelFormatter)
		text, _ := chartOpt.SeriesList[0].Label.LabelFormatter(0, "a", 10)
		assert.Equal(t, "25%", text)
	})

	t.Run("position_bottom_offset", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [{
				"type": "bar", "data": [10], "label": {"position": "bottom", "distance": 8}
			}]}`)
		require.Len(t, chartOpt.SeriesList, 1)
		assert.Equal(t, OffsetInt{Top: 16}, chartOpt.SeriesList[0].Label.Offset)
		assert.Equal(t, 8, chartOpt.SeriesList[0].Label.Distance)
	})

	t.Run("non_string_ignored", func(t *testing.T) {
		_, chartOpt := mustParseEChartsOption(t, `{"series": [{
				"type": "bar", "data": [10], "label": {"formatter": {"a": 1}}
			}]}`)
		require.Len(t, chartOpt.SeriesList, 1)
		assert.Nil(t, chartOpt.SeriesList[0].Label.LabelFormatter)
	})
}

func TestRenderEChartsToSVG(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		jsonData string
	}{
		{
			name: "detailed",
			jsonData: `{
		"title": {
			"text": "Rainfall vs Evaporation",
			"subtext": "Fake Data"
		},
		"legend": {
			"data": [
				"Rainfall",
				"Evaporation"
			]
		},
		"padding": [10, 30, 10, 10],
		"xAxis": [
			{
				"type": "category",
				"data": [
					"Jan",
					"Feb",
					"Mar",
					"Apr",
					"May",
					"Jun",
					"Jul",
					"Aug",
					"Sep",
					"Oct",
					"Nov",
					"Dec"
				]
			}
		],
		"series": [
			{
				"name": "Rainfall",
				"type": "bar",
				"data": [
					2,
					4.9,
					7,
					23.2,
					25.6,
					76.7,
					135.6,
					162.2,
					32.6,
					20,
					6.4,
					3.3
				],
				"markPoint": {
					"data": [
						{
							"type": "max"
						},
						{
							"type": "min"
						}
					]
				},
				"markLine": {
					"data": [
						{
							"type": "average"
						}
					]
				}
			},
			{
				"name": "Evaporation",
				"type": "bar",
				"data": [
					2.6,
					5.9,
					9,
					26.4,
					28.7,
					70.7,
					175.6,
					182.2,
					48.7,
					18.8,
					6,
					2.3
				],
				"markPoint": {
					"data": [
						{
							"type": "max"
						},
						{
							"type": "min"
						}
					]
				},
				"markLine": {
					"data": [
						{
							"type": "average"
						}
					]
				}
			}
		]
	}`,
		},
		{
			name: "basic_bar_chart",
			jsonData: `{
				"title": { "text": "Sales" },
				"xAxis": { "type": "category", "data": ["Jan", "Feb"] },
				"yAxis": { "type": "value" },
				"series": [{ "data": [100, 200], "type": "bar" }]
			}`,
		},
		{
			name: "axis_styling",
			jsonData: `{
				"xAxis": { "axisLabel": { "color": "#ff0000", "fontSize": 14 } },
				"yAxis": { "axisLabel": { "color": "#00ff00", "fontSize": 12 } },
				"series": [{ "data": [10, 20], "type": "bar" }]
			}`,
		},
		{
			name: "title_and_axis_labels_hidden",
			jsonData: `{
				"title": {
					"show": false,
					"text": "Hidden Title"
				},
				"xAxis": { "axisLabel": { "show": false }, "type": "category", "data": ["X1", "X2"] },
				"yAxis": { "axisLabel": { "show": false }, "type": "value" },
				"series": [{ "data": [5, 15], "type": "bar" }]
			}`,
		},
		{
			name: "legend_border_color",
			jsonData: `{
				"legend": {
					"borderColor": "#00ff00",
					"data": ["Series1"]
				},
				"xAxis": { "axisLabel": { "show": false }, "type": "category", "data": ["A", "B"] },
				"yAxis": { "axisLabel": { "show": false }, "type": "value" },
				"series": [{ "data": [20, 30], "type": "line" }]
			}`,
		},
		{
			name: "yaxis_line_show",
			jsonData: `{
				"yAxis": {
					"axisLine": { "show": true, "lineStyle": { "color": "#ff0000", "opacity": 0.8 } }
				},
				"series": [{ "data": [5, 15], "type": "bar" }]
			}`,
		},
		{
			name: "dual_yaxis",
			jsonData: `{
				"xAxis": { "type": "category", "data": ["Jan", "Feb"] },
				"yAxis": [
					{ "type": "value", "axisLabel": { "color": "#ff0000" } },
					{ "type": "value", "axisLabel": { "color": "#0000ff" } }
				],
				"series": [
					{ "data": [30, 60], "type": "bar", "yAxisIndex": 0 },
					{ "data": [1.5, 3.2], "type": "line", "yAxisIndex": 1 }
				]
			}`,
		},
		{
			name: "background_color",
			jsonData: `{
				"backgroundColor": "#e0e0e0",
				"xAxis": { "axisLabel": { "show": false }, "type": "category", "data": ["A", "B"] },
				"yAxis": { "axisLabel": { "show": false }, "type": "value" },
				"series": [{ "data": [40, 70], "type": "line" }]
			}`,
		},
		{
			name: "title_border",
			jsonData: `{
				"title": {
					"text": "Title",
					"borderColor": "#00ff00"
				},
				"xAxis": { "axisLabel": { "show": false }, "type": "category", "data": ["A", "B"] },
				"yAxis": { "axisLabel": { "show": false }, "type": "value" },
				"series": [{ "data": [40, 70], "type": "line" }]
			}`,
		},
		{
			name: "stacked_bars",
			jsonData: `{
				"xAxis": { "type": "category", "data": ["Q1", "Q2", "Q3"] },
				"series": [
					{ "name": "Online", "type": "bar", "stack": "total", "data": [120, 200, 150] },
					{ "name": "Retail", "type": "bar", "stack": "total", "data": [80, 70, 110] }
				]
			}`,
		},
		{
			name: "line_symbols",
			jsonData: `{
				"xAxis": { "type": "category", "data": ["A", "B", "C", "D"] },
				"series": [
					{ "name": "Circle", "type": "line", "symbol": "circle", "symbolSize": 10, "data": [10, 30, 20, 40] },
					{ "name": "Square", "type": "line", "symbol": "rect", "symbolSize": 8, "data": [25, 15, 35, 30] },
					{ "name": "None", "type": "line", "symbol": "none", "data": [40, 25, 45, 15] }
				]
			}`,
		},
		{
			name: "line_smooth_area",
			jsonData: `{
				"xAxis": { "type": "category", "data": ["Mon", "Tue", "Wed", "Thu", "Fri"] },
				"series": [
					{ "name": "Smooth", "type": "line", "smooth": true, "lineStyle": { "width": 3 }, "data": [15, 35, 25, 45, 30] },
					{ "name": "Area", "type": "line", "areaStyle": { "opacity": 0.3 }, "data": [30, 20, 40, 35, 50] }
				]
			}`,
		},
		{
			name: "bar_width_and_gap",
			jsonData: `{
				"xAxis": { "type": "category", "data": ["A", "B", "C"] },
				"series": [
					{ "name": "S1", "type": "bar", "barWidth": "25%", "barGap": "20%", "data": [40, 70, 55] },
					{ "name": "S2", "type": "bar", "barWidth": "25%", "data": [30, 50, 65] }
				]
			}`,
		},
		{
			name: "doughnut_radius_formatter",
			jsonData: `{
				"series": [{
					"name": "Share", "type": "doughnut", "radius": ["40%", "70%"],
					"label": { "formatter": "{b}: {d}%" },
					"data": [
						{ "value": 40, "name": "Alpha" },
						{ "value": 30, "name": "Beta" },
						{ "value": 30, "name": "Gamma" }
					]
				}]
			}`,
		},
		{
			name: "axis_titles_and_rotation",
			jsonData: `{
				"xAxis": {
					"type": "category", "data": ["Jan", "Feb", "Mar", "Apr"],
					"name": "Month", "nameTextStyle": { "color": "#ff0000", "fontSize": 12 },
					"axisLabel": { "rotate": 30 }
				},
				"yAxis": {
					"name": "Value", "nameTextStyle": { "color": "#0000ff", "fontSize": 12 },
					"axisLabel": { "rotate": 45 }
				},
				"series": [{ "name": "S", "type": "bar", "data": [10, 25, 15, 30] }]
			}`,
		},
		{
			name: "label_formatter_position",
			jsonData: `{
				"xAxis": { "type": "category", "data": ["A", "B", "C"] },
				"series": [{
					"name": "Sales", "type": "bar",
					"label": { "show": true, "position": "top", "formatter": "{a}: {c}" },
					"data": [10, 25, 15]
				}]
			}`,
		},
		{
			name: "label_position_bottom",
			jsonData: `{
				"xAxis": { "type": "category", "data": ["A", "B", "C"] },
				"series": [{
					"name": "Sales", "type": "bar",
					"label": { "show": true, "position": "bottom", "distance": 8 },
					"data": [10, 25, 15]
				}]
			}`,
		},
		{
			name: "candlestick",
			jsonData: `{
				"title": { "text": "KLine" },
				"xAxis": { "type": "category", "data": ["D1", "D2", "D3", "D4", "D5", "D6", "D7", "D8"] },
				"series": [{
					"name": "K",
					"type": "candlestick",
					"markPoint": { "data": [{ "type": "max" }] },
					"data": [
						[20, 34, 18, 38],
						[38, 28, 25, 42],
						[28, 22, 15, 30],
						null,
						[22, 35, 20, 37],
						[35, 48, 33, 52],
						[48, 40, 36, 50],
						[40, 55, 38, 58]
					]
				}]
			}`,
		},
		{
			name: "violin",
			jsonData: `{
				"title": { "text": "Violin" },
				"xAxis": { "type": "category", "data": ["A", "B", "C", "D", "E"] },
				"series": [{
					"name": "Dist",
					"type": "violin",
					"data": [[2, 8], [1, 6], [5], null, [4, 9]]
				}]
			}`,
		},
		{
			name: "boxplot",
			jsonData: `{
				"title": { "text": "Boxplot" },
				"xAxis": { "type": "category", "data": ["A", "B", "C", "D"] },
				"series": [{
					"name": "Dist",
					"type": "boxplot",
					"markPoint": { "data": [{ "type": "max" }] },
					"data": [
						[20, 40, 55, 70, 90],
						[10, 30, 45, 60, 80],
						null,
						[15, 45, 60, 75, 95]
					]
				}]
			}`,
		},
		{
			name: "dual_yaxis_right",
			jsonData: `{
				"xAxis": { "type": "category", "data": ["Jan", "Feb", "Mar"] },
				"yAxis": [
					{ "type": "value", "name": "Left" },
					{ "type": "value", "name": "Right", "position": "right", "axisLabel": { "margin": 12 } }
				],
				"series": [
					{ "name": "Bars", "type": "bar", "yAxisIndex": 0, "data": [30, 60, 45] },
					{ "name": "Line", "type": "line", "yAxisIndex": 1, "data": [1.5, 3.2, 2.4] }
				]
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := RenderEChartsToSVG(tt.jsonData)
			require.NoError(t, err)
			assertTestdataSVG(t, data)
		})
	}
}

func TestEChartsEmptySeriesWithAreaStyle(t *testing.T) {
	t.Parallel()

	// a series with area styling but no data points must render as an empty
	// chart, not panic on the area-fill path (index out of range [-1])
	for _, tt := range []struct{ name, option string }{
		{
			"string_color",
			`{"series":[{"areaStyle":{"color":"#3af"},"type":"line"}],
				"xAxis":{"data":["a","b"],"type":"category"},"yAxis":{}}`,
		},
		{
			"empty_object",
			`{"series":[{"areaStyle":{},"type":"line"}],"xAxis":{"data":["a","b"]},"yAxis":{}}`,
		},
		{
			"no_type",
			`{"series":[{"areaStyle":{"color":"#3af"}}],
				"xAxis":{"data":["a","b"],"type":"category"},"yAxis":{}}`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := RenderEChartsToSVG(tt.option)
			require.NoError(t, err)
			assert.NotEmpty(t, data)
		})
	}
}

func TestLineChartEmptySeriesStackedWithAreaStyle(t *testing.T) {
	t.Parallel()

	// stacked empty series take the accumulated-line area path; both must not panic
	data, err := RenderEChartsToSVG(`{"series":[
		{"areaStyle":{},"type":"line","stack":"s"},
		{"data":[1,2],"type":"line","stack":"s"}],
		"xAxis":{"data":["a","b"]},"yAxis":{}}`)
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	data, err = RenderEChartsToSVG(`{"series":[
		{"areaStyle":{},"type":"line","stack":"s"},
		{"areaStyle":{},"type":"line","stack":"s"}],
		"xAxis":{"data":["a","b"]},"yAxis":{}}`)
	require.NoError(t, err)
	assert.NotEmpty(t, data)
}
