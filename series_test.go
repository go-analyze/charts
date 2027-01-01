package charts

import (
	"math"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSeriesLists(t *testing.T) {
	t.Parallel()

	values := [][]float64{
		{1, 2},
		{10},
		{1, 2, 3, 4, 5, 6, 7, 8, 9},
	}
	for i, tc := range []string{ChartTypeLine, ChartTypeBar, ChartTypeHorizontalBar} {
		t.Run(strconv.Itoa(i)+"-"+tc, func(t *testing.T) {
			var seriesList seriesList
			switch tc { // switch case to ensure chart type and generic type match expectations
			case ChartTypeLine:
				seriesList = NewSeriesListLine(values)
				assert.Len(t, filterSeriesList[LineSeriesList](seriesList, ChartTypeLine), 3)
				assert.Empty(t, filterSeriesList[BarSeriesList](seriesList, ChartTypeBar))
			case ChartTypeBar:
				seriesList = NewSeriesListBar(values)
				assert.Len(t, filterSeriesList[BarSeriesList](seriesList, ChartTypeBar), 3)
				assert.Empty(t, filterSeriesList[LineSeriesList](seriesList, ChartTypeLine))
			case ChartTypeHorizontalBar:
				seriesList = NewSeriesListGeneric(values, ChartTypeHorizontalBar)
				assert.Len(t, filterSeriesList[BarSeriesList](seriesList, ChartTypeHorizontalBar), 3)
				assert.Empty(t, filterSeriesList[LineSeriesList](seriesList, ChartTypeLine))
			default:
				require.Fail(t, "Need to implement chart type test")
			}

			min, max, sumMin, sumMax := getSeriesMinMaxSumMax(seriesList, 0, true)
			assert.InDelta(t, float64(12), sumMax, 0)
			assert.InDelta(t, float64(1), sumMin, 0)
			assert.InDelta(t, float64(10), max, 0)
			assert.InDelta(t, float64(1), min, 0)
		})
	}
}

func TestFilterSeriesListCandlestick(t *testing.T) {
	t.Parallel()

	generic := GenericSeriesList{
		{Values: []float64{1, 2}, Type: ChartTypeCandlestick},
		{Values: []float64{3, 4}, Type: ChartTypeLine},
	}

	filtered := filterSeriesList[CandlestickSeriesList](generic, ChartTypeCandlestick)
	assert.Len(t, filtered, 1)
	require.Len(t, filtered[0].Data, 2)
	assert.InDelta(t, 1.0, filtered[0].Data[0].Open, 0)
	assert.InDelta(t, 2.0, filtered[0].Data[1].Close, 0)
}

func TestFilterSeriesListSumConversion(t *testing.T) {
	t.Parallel()

	values := []float64{2, GetNullValue(), math.NaN(), math.Inf(1), 3} // valid sum is 5

	pie := filterSeriesList[PieSeriesList](GenericSeriesList{
		{Values: values, Type: ChartTypePie},
	}, ChartTypePie)
	require.Len(t, pie, 1)
	assert.InDelta(t, 5.0, pie[0].Value, 0)

	doughnut := filterSeriesList[DoughnutSeriesList](GenericSeriesList{
		{Values: values, Type: ChartTypeDoughnut},
	}, ChartTypeDoughnut)
	require.Len(t, doughnut, 1)
	assert.InDelta(t, 5.0, doughnut[0].Value, 0)

	funnel := filterSeriesList[FunnelSeriesList](GenericSeriesList{
		{Values: values, Type: ChartTypeFunnel},
	}, ChartTypeFunnel)
	require.Len(t, funnel, 1)
	assert.InDelta(t, 5.0, funnel[0].Value, 0)
}

func TestFilterSeriesListUnknownType(t *testing.T) {
	t.Parallel()

	generic := GenericSeriesList{
		{Values: []float64{1, 2}, Type: ChartTypeLine},
	}

	filtered := filterSeriesList[LineSeriesList](generic, "unknown")
	assert.Empty(t, filtered)
}

func TestFilterSeriesListViolinRoundTrip(t *testing.T) {
	t.Parallel()

	original := NewSeriesListViolin([][][2]float64{
		{{0.1, 0.2}, {0.4, 0.6}, {0.2, 0.1}},
		{{0.2, 0.1}, {0.5, 0.4}},
	}, ViolinSeriesOption{
		Names:    []string{"A", "B"},
		MarkLine: NewMarkLine(SeriesMarkTypeAverage, SeriesMarkTypeMedian),
	})
	generic := original.ToGenericSeriesList()
	reconstructed := filterSeriesList[ViolinSeriesList](generic, ChartTypeViolin)

	require.Len(t, reconstructed, len(original))
	for i := range original {
		assert.Equal(t, original[i].Name, reconstructed[i].Name)
		assert.Equal(t, original[i].MarkLine, reconstructed[i].MarkLine)
	}
}

func TestFilterSeriesListViolinExcludesOtherTypes(t *testing.T) {
	t.Parallel()

	generic := GenericSeriesList{
		{Values: []float64{0.1, 0.2, 0.3, 0.4}, Type: ChartTypeViolin},
		{Values: []float64{1, 2, 3}, Type: ChartTypeLine},
	}

	violinFiltered := filterSeriesList[ViolinSeriesList](generic, ChartTypeViolin)
	lineFiltered := filterSeriesList[LineSeriesList](generic, ChartTypeLine)

	assert.Len(t, violinFiltered, 1)
	assert.Len(t, lineFiltered, 1)
}

func TestFilterSeriesListHorizontalViolin(t *testing.T) {
	t.Parallel()

	generic := GenericSeriesList{
		{
			Values: []float64{0.1, 0.2, 0.3, 0.4},
			Type:   ChartTypeHorizontalViolin,
			Name:   "H",
		},
		{
			Values: []float64{0.2, 0.1},
			Type:   ChartTypeViolin,
			Name:   "V",
		},
	}

	horizontal := filterSeriesList[ViolinSeriesList](generic, ChartTypeHorizontalViolin)
	require.Len(t, horizontal, 1)
	assert.Equal(t, "H", horizontal[0].Name)
	require.Len(t, horizontal[0].Data, 2)
	assert.InDelta(t, 0.1, horizontal[0].Data[0][0], 0.0)
	assert.InDelta(t, 0.2, horizontal[0].Data[0][1], 0.0)
	assert.InDelta(t, 0.3, horizontal[0].Data[1][0], 0.0)
	assert.InDelta(t, 0.4, horizontal[0].Data[1][1], 0.0)
}

func TestViolinGenericPairEncodingPreserved(t *testing.T) {
	t.Parallel()

	nanValue := math.NaN()
	original := ViolinSeriesList{
		{
			Data: [][2]float64{
				{0.1, 0.2},
				{GetNullValue(), 0.7},
				{nanValue, 0.9},
			},
			Name: "A",
		},
	}

	generic := original.ToGenericSeriesList()
	require.Len(t, generic, 1)
	require.Len(t, generic[0].Values, 6)
	assert.InDelta(t, 0.1, generic[0].Values[0], 0.0)
	assert.InDelta(t, 0.2, generic[0].Values[1], 0.0)
	assert.InDelta(t, GetNullValue(), generic[0].Values[2], 0.0)
	assert.InDelta(t, 0.7, generic[0].Values[3], 0.0)
	assert.True(t, math.IsNaN(generic[0].Values[4]))
	assert.InDelta(t, 0.9, generic[0].Values[5], 0.0)

	reconstructed := filterSeriesList[ViolinSeriesList](generic, ChartTypeViolin)
	require.Len(t, reconstructed, 1)
	require.Len(t, reconstructed[0].Data, 3)
	assert.InDelta(t, GetNullValue(), reconstructed[0].Data[1][0], 0.0)
	assert.True(t, math.IsNaN(reconstructed[0].Data[2][0]))
}

func TestViolinValueExpansionParity(t *testing.T) {
	t.Parallel()

	rawValues := []float64{
		0.1, 0.2,
		GetNullValue(), 0.7,
		math.NaN(), 0.9,
		0.5, math.Inf(1),
		0.3, // odd tail must be ignored
	}
	pairs := [][2]float64{
		{0.1, 0.2},
		{GetNullValue(), 0.7},
		{math.NaN(), 0.9},
		{0.5, math.Inf(1)},
	}

	// generic series has no Side field, so it always expands both sides
	generic := GenericSeries{
		Type:   ChartTypeViolin,
		Values: rawValues,
	}
	violin := ViolinSeries{
		Data: pairs,
	}

	assert.Equal(t, generic.getValues(), violin.getValues())
}

func TestGetSeriesMinMaxSumMaxViolin(t *testing.T) {
	t.Parallel()

	seriesList := NewSeriesListViolin([][][2]float64{
		{{0.1, 0.2}, {GetNullValue(), 0.8}},
		{{0.3, 0.4}},
	})

	min, max, sumMin, sumMax := getSeriesMinMaxSumMax(seriesList, 0, true)
	assert.InDelta(t, -0.8, min, 0.0)
	assert.InDelta(t, 0.8, max, 0.0)
	assert.InDelta(t, -0.8, sumMin, 0.0)
	assert.InDelta(t, 0.8, sumMax, 0.0)
}

func TestGetSeriesMinMaxSumMaxViolinGeneric(t *testing.T) {
	t.Parallel()

	generic := NewSeriesListViolin([][][2]float64{
		{{0.1, 0.2}, {GetNullValue(), 0.8}},
		{{0.3, 0.4}},
	}).ToGenericSeriesList()

	min, max, sumMin, sumMax := getSeriesMinMaxSumMax(generic, 0, true)
	assert.InDelta(t, -0.8, min, 0.0)
	assert.InDelta(t, 0.8, max, 0.0)
	assert.InDelta(t, -0.8, sumMin, 0.0)
	assert.InDelta(t, 0.8, sumMax, 0.0)
}

func TestNewSeriesListViolin(t *testing.T) {
	t.Parallel()

	seriesList := NewSeriesListViolin([][][2]float64{
		{{0.1, 0.2}, {0.3, 0.4}},
		{{0.5, 0.6}},
	}, ViolinSeriesOption{
		Names:    []string{"A", "B"},
		MarkLine: NewMarkLine(SeriesMarkTypeAverage),
	})

	require.Len(t, seriesList, 2)
	assert.Equal(t, "A", seriesList[0].Name)
	assert.Equal(t, "B", seriesList[1].Name)
	assert.Equal(t, [][2]float64{{0.1, 0.2}, {0.3, 0.4}}, seriesList[0].Data)
	assert.Equal(t, NewMarkLine(SeriesMarkTypeAverage), seriesList[0].MarkLine)
	assert.Equal(t, NewMarkLine(SeriesMarkTypeAverage), seriesList[1].MarkLine)
}

func TestGetSeriesMinMaxSumMaxEmpty(t *testing.T) {
	t.Parallel()

	empty := NewSeriesListLine([][]float64{{}})
	min, max, sumMin, sumMax := getSeriesMinMaxSumMax(empty, 0, true)
	assert.InDelta(t, 0.0, min, 0)
	assert.InDelta(t, 0.0, max, 0)
	assert.InDelta(t, 0.0, sumMin, 0)
	assert.InDelta(t, 0.0, sumMax, 0)

	nullVals := NewSeriesListLine([][]float64{{GetNullValue(), GetNullValue()}})
	min, max, sumMin, sumMax = getSeriesMinMaxSumMax(nullVals, 0, true)
	assert.InDelta(t, 0.0, min, 0)
	assert.InDelta(t, 0.0, max, 0)
	assert.InDelta(t, 0.0, sumMin, 0)
	assert.InDelta(t, 0.0, sumMax, 0)
}

func TestGetSeriesMinMaxSumMaxNegative(t *testing.T) {
	t.Parallel()

	t.Run("mixed_sign", func(t *testing.T) {
		seriesList := NewSeriesListBar([][]float64{
			{3, -3},
			{3, -3},
			{-4, -3},
		})
		min, max, sumMin, sumMax := getSeriesMinMaxSumMax(seriesList, 0, true)
		assert.InDelta(t, -4.0, min, 0)
		assert.InDelta(t, 3.0, max, 0)
		assert.InDelta(t, -9.0, sumMin, 0)
		assert.InDelta(t, 6.0, sumMax, 0) // positive stack extent, above the net sum of 2
	})

	t.Run("null_interleaved", func(t *testing.T) {
		seriesList := NewSeriesListBar([][]float64{
			{5, GetNullValue()},
			{-3, -6},
		})
		min, max, sumMin, sumMax := getSeriesMinMaxSumMax(seriesList, 0, true)
		assert.InDelta(t, -6.0, min, 0)
		assert.InDelta(t, 5.0, max, 0)
		assert.InDelta(t, -6.0, sumMin, 0)
		assert.InDelta(t, 5.0, sumMax, 0)
	})
}

func TestExpandSingleValueScatterSeries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		values []float64
	}{
		{
			name:   "empty",
			values: []float64{},
		},
		{
			name:   "single",
			values: []float64{42},
		},
		{
			name:   "multiple",
			values: []float64{1, 2, 3},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := expandSingleValueScatterSeries(tc.values)

			assert.Len(t, got, len(tc.values))
			for i, v := range tc.values {
				require.Len(t, got[i], 1)
				assert.InDelta(t, v, got[i][0], 0.0)
			}
		})
	}
}

func TestSumSeries(t *testing.T) {
	t.Parallel()

	type summableSeries interface {
		SumSeries() []float64
	}
	testTypes := []struct {
		name       string
		seriesFact func([][]float64) summableSeries
	}{
		{
			name: "line",
			seriesFact: func(values [][]float64) summableSeries {
				return NewSeriesListLine(values)
			},
		},
		{
			name: "bar",
			seriesFact: func(values [][]float64) summableSeries {
				return NewSeriesListBar(values)
			},
		},
	}
	tests := []struct {
		name     string
		values   [][]float64
		expected []float64
	}{
		{
			name:     "empty",
			values:   [][]float64{},
			expected: []float64{},
		},
		{
			name:     "single",
			values:   [][]float64{{1.5, 2.5}},
			expected: []float64{4.0},
		},
		{
			name: "multiple",
			values: [][]float64{
				{1, 2, 3},
				{4, 5, 6},
			},
			expected: []float64{6, 15},
		},
		{
			name: "unequal_data_length",
			values: [][]float64{
				{1, 2},
				{3, 4, 5},
			},
			expected: []float64{3, 12},
		},
		{
			name: "null_values",
			values: [][]float64{
				{GetNullValue(), 2, 3},
				{4, GetNullValue(), 6},
			},
			expected: []float64{5, 10},
		},
		{
			name: "nan_inf_values",
			values: [][]float64{
				{math.NaN(), 2, 3},
				{4, math.Inf(1), 6},
				{math.Inf(-1), GetNullValue(), 1},
			},
			expected: []float64{5, 10, 1},
		},
	}

	for _, typeCase := range testTypes {
		for _, tc := range tests {
			t.Run(typeCase.name+"-"+tc.name, func(t *testing.T) {
				series := typeCase.seriesFact(tc.values)
				result := series.SumSeries()

				assert.Equal(t, tc.expected, result)
			})
		}
	}
}

func TestCircularSeriesSumMax(t *testing.T) {
	t.Parallel()

	type circularSeries interface {
		SumSeries() float64
		MaxValue() float64
	}
	testTypes := []struct {
		name       string
		seriesFact func([]float64) circularSeries
	}{
		{
			name: "pie",
			seriesFact: func(values []float64) circularSeries {
				return NewSeriesListPie(values)
			},
		},
		{
			name: "doughnut",
			seriesFact: func(values []float64) circularSeries {
				return NewSeriesListDoughnut(values)
			},
		},
	}
	tests := []struct {
		name        string
		values      []float64
		expectedSum float64
		expectedMax float64
	}{
		{
			name:        "valid_values",
			values:      []float64{1, 2, 3},
			expectedSum: 6,
			expectedMax: 3,
		},
		{
			name:        "null_values",
			values:      []float64{GetNullValue(), 2, 3},
			expectedSum: 5,
			expectedMax: 3,
		},
		{
			name:        "nan_inf_values",
			values:      []float64{math.NaN(), math.Inf(1), 2, math.Inf(-1), 3},
			expectedSum: 5,
			expectedMax: 3,
		},
	}

	for _, typeCase := range testTypes {
		for _, tc := range tests {
			t.Run(typeCase.name+"-"+tc.name, func(t *testing.T) {
				series := typeCase.seriesFact(tc.values)

				assert.InDelta(t, tc.expectedSum, series.SumSeries(), 0)
				assert.InDelta(t, tc.expectedMax, series.MaxValue(), 0)
			})
		}
	}
}

func TestSumSeriesValues(t *testing.T) {
	t.Parallel()

	type summableSeries interface {
		SumSeriesValues() []float64
	}
	testTypes := []struct {
		name       string
		seriesFact func([][]float64) summableSeries
	}{
		{
			name: "line",
			seriesFact: func(values [][]float64) summableSeries {
				return NewSeriesListLine(values)
			},
		},
		{
			name: "bar",
			seriesFact: func(values [][]float64) summableSeries {
				return NewSeriesListBar(values)
			},
		},
	}
	tests := []struct {
		name     string
		values   [][]float64
		expected []float64
	}{
		{
			name:     "empty",
			values:   [][]float64{},
			expected: []float64{},
		},
		{
			name:     "single",
			values:   [][]float64{{1.5, 2.5}},
			expected: []float64{1.5, 2.5},
		},
		{
			name:     "single_null_passthrough",
			values:   [][]float64{{1.5, GetNullValue(), 2.5}},
			expected: []float64{1.5, GetNullValue(), 2.5},
		},
		{
			name: "multiple",
			values: [][]float64{
				{1, 2, 3},
				{4, 5, 6},
			},
			expected: []float64{5, 7, 9},
		},
		{
			name: "unequal_data_length",
			values: [][]float64{
				{1, 2},
				{3, 4, 5},
			},
			expected: []float64{4, 6, 5},
		},
		{
			name: "null_values",
			values: [][]float64{
				{GetNullValue(), 2, 3},
				{4, GetNullValue(), 6},
			},
			expected: []float64{4, 2, 9},
		},
		{
			name: "nan_inf_values",
			values: [][]float64{
				{math.NaN(), 2, 3},
				{4, math.Inf(1), 6},
			},
			expected: []float64{4, 2, 9},
		},
		{
			name: "all_invalid_column",
			values: [][]float64{
				{GetNullValue(), 2},
				{math.NaN(), 4},
			},
			expected: []float64{0, 6},
		},
	}

	for _, typeCase := range testTypes {
		for _, tc := range tests {
			t.Run(typeCase.name+"-"+tc.name, func(t *testing.T) {
				series := typeCase.seriesFact(tc.values)
				result := series.SumSeriesValues()

				assert.Equal(t, tc.expected, result)
			})
		}
	}
}

func TestSumSeriesDataAndMaxCount(t *testing.T) {
	t.Parallel()

	seriesList := LineSeriesList{
		{Values: []float64{1, 2}, YAxisIndex: 0},
		{Values: []float64{3, 4, 5}, YAxisIndex: 1},
		{Values: []float64{6}, YAxisIndex: 0},
	}

	assert.Equal(t, []float64{10, 6, 5}, sumSeriesData(seriesList, -1))
	assert.Equal(t, []float64{7, 2, 0}, sumSeriesData(seriesList, 0))
	assert.Equal(t, []float64{3, 4, 5}, sumSeriesData(seriesList, 1))
	assert.Equal(t, 3, getSeriesMaxDataCount(seriesList))

	invalidList := LineSeriesList{
		{Values: []float64{math.NaN(), 2, math.NaN()}, YAxisIndex: 0},
		{Values: []float64{3, math.Inf(1), GetNullValue()}, YAxisIndex: 0},
		{Values: []float64{GetNullValue(), GetNullValue(), math.Inf(-1)}, YAxisIndex: 0},
	}
	assert.Equal(t, []float64{3, 2, 0}, sumSeriesData(invalidList, -1))

	nullSingle := LineSeriesList{{Values: []float64{1, GetNullValue(), 3}}}
	assert.Equal(t, []float64{1, GetNullValue(), 3}, sumSeriesData(nullSingle, -1)) // passthrough preserves nulls
}

func TestStackedSeriesBounds(t *testing.T) {
	t.Parallel()

	t.Run("single_axis", func(t *testing.T) {
		first, last := stackedSeriesBounds(LineSeriesList{
			{Values: []float64{1}}, {Values: []float64{2}}, {Values: []float64{3}},
		})

		assert.Equal(t, 0, first)
		assert.Equal(t, 2, last)
	})
	t.Run("interleaved_axis", func(t *testing.T) {
		first, last := stackedSeriesBounds(LineSeriesList{
			{Values: []float64{1}, YAxisIndex: 1},
			{Values: []float64{2}, YAxisIndex: 0},
			{Values: []float64{3}, YAxisIndex: 0},
			{Values: []float64{4}, YAxisIndex: 1},
		})

		assert.Equal(t, 1, first)
		assert.Equal(t, 2, last)
	})
	t.Run("no_stacked_series", func(t *testing.T) {
		first, last := stackedSeriesBounds(LineSeriesList{{Values: []float64{1}, YAxisIndex: 1}})

		assert.Equal(t, -1, first)
		assert.Equal(t, -1, last)
	})
}

func TestNextStackedSeriesIndex(t *testing.T) {
	t.Parallel()

	seriesList := LineSeriesList{
		{Values: []float64{1}, YAxisIndex: 0},
		{Values: []float64{2}, YAxisIndex: 1},
		{Values: []float64{3}, YAxisIndex: 0},
		{Values: []float64{4}, YAxisIndex: 1},
	}

	assert.Equal(t, 2, nextStackedSeriesIndex(seriesList, 0))
	assert.Equal(t, 2, nextStackedSeriesIndex(seriesList, 1))
	assert.Equal(t, -1, nextStackedSeriesIndex(seriesList, 2))
	assert.Equal(t, -1, nextStackedSeriesIndex(seriesList, 3))
}

func TestScatterSeriesAvgValues(t *testing.T) {
	t.Parallel()

	seriesList := NewSeriesListScatterMultiValue([][][]float64{
		{
			{2, 4},                       // avg 3
			{5, GetNullValue()},          // skip null
			{math.NaN(), math.Inf(1), 8}, // skip nan/inf
			{GetNullValue(), math.NaN()}, // no valid samples
		},
	})

	expected := []float64{3, 5, 8, GetNullValue()}
	assert.Equal(t, expected, seriesList[0].avgValues())
	assert.Equal(t, expected, seriesList.ToGenericSeriesList()[0].Values)
}

func TestSeriesSummary(t *testing.T) {
	t.Parallel()

	seriesList := NewSeriesListLine([][]float64{
		{10},
		{1, 2},
		{1, 2, 3},
		{1, 2, 3, 4},
		{3, 7, 11, 13},
		{GetNullValue()},
		{10, GetNullValue()},
		{1, GetNullValue(), 2},
	})

	t.Run("empty_series", func(t *testing.T) {
		assert.Equal(t, PopulationSummary{
			MaxFirstIndex: -1,
			MaxIndex:      -1,
			MinFirstIndex: -1,
			MinIndex:      -1,
			AverageIndex:  -1,
			MedianIndex:   -1,
		}, summarizePopulationData(nil))
	})
	t.Run("one_value", func(t *testing.T) {
		assert.Equal(t, PopulationSummary{
			Max:               10,
			MaxFirstIndex:     0,
			MaxIndex:          0,
			Min:               10,
			MinFirstIndex:     0,
			MinIndex:          0,
			Average:           10,
			AverageIndex:      0,
			Median:            10,
			MedianIndex:       0,
			StandardDeviation: 0.0,
			Skewness:          0.0,
			Kurtosis:          0.0,
		}, seriesList[0].Summary())
	})
	t.Run("two_values", func(t *testing.T) {
		assert.Equal(t, PopulationSummary{
			Max:               2,
			MaxIndex:          1,
			MaxFirstIndex:     1,
			Min:               1,
			MinFirstIndex:     0,
			MinIndex:          0,
			Average:           1.5,
			AverageIndex:      0,
			Median:            1.5,
			MedianIndex:       0,
			StandardDeviation: 0.5,
			Skewness:          0.0,
			Kurtosis:          1.0,
		}, seriesList[1].Summary())
	})
	t.Run("three_values", func(t *testing.T) {
		assert.Equal(t, PopulationSummary{
			Max:               3,
			MaxFirstIndex:     2,
			MaxIndex:          2,
			Min:               1,
			MinFirstIndex:     0,
			MinIndex:          0,
			Average:           2,
			AverageIndex:      1,
			Median:            2,
			MedianIndex:       1,
			StandardDeviation: math.Sqrt(2.0 / 3.0),
			Skewness:          0.0,
			Kurtosis:          1.5,
		}, seriesList[2].Summary())
	})
	t.Run("four_values", func(t *testing.T) {
		assert.Equal(t, PopulationSummary{
			Max:               4,
			MaxFirstIndex:     3,
			MaxIndex:          3,
			Min:               1,
			MinFirstIndex:     0,
			MinIndex:          0,
			Average:           2.5,
			AverageIndex:      1,
			Median:            2.5,
			MedianIndex:       1,
			StandardDeviation: 1.118033988749895,
			Skewness:          0.0,
			Kurtosis:          1.64,
		}, seriesList[3].Summary())
	})
	t.Run("prime_values", func(t *testing.T) {
		assert.Equal(t, PopulationSummary{
			Max:               13,
			MaxFirstIndex:     3,
			MaxIndex:          3,
			Min:               3,
			MinFirstIndex:     0,
			MinIndex:          0,
			Average:           8.5,
			AverageIndex:      1,
			Median:            9,
			MedianIndex:       1,
			StandardDeviation: 3.840572873934304,
			Skewness:          -0.2780305556539629,
			Kurtosis:          1.5733984487216317,
		}, seriesList[4].Summary())
	})
	t.Run("large_offset", func(t *testing.T) {
		const base = 1_700_000_000_000
		series := LineSeries{Values: []float64{base, base + 1, GetNullValue(), base + 2, base + 3, base + 4}}
		summary := series.Summary()
		assert.InDelta(t, math.Sqrt2, summary.StandardDeviation, 1e-12)
		assert.InDelta(t, 0, summary.Skewness, 1e-12)
		assert.InDelta(t, 1.7, summary.Kurtosis, 1e-12)
	})
	t.Run("constant_fraction", func(t *testing.T) {
		series := LineSeries{Values: []float64{0.1, 0.1, 0.1}}
		summary := series.Summary()
		assert.Zero(t, summary.StandardDeviation)
		assert.Zero(t, summary.Skewness)
		assert.Zero(t, summary.Kurtosis)
	})
	t.Run("null_only", func(t *testing.T) {
		assert.Equal(t, PopulationSummary{
			MaxFirstIndex: -1,
			MaxIndex:      -1,
			MinFirstIndex: -1,
			MinIndex:      -1,
			AverageIndex:  -1,
			MedianIndex:   -1,
		}, seriesList[5].Summary())
	})
	t.Run("value_null", func(t *testing.T) {
		assert.Equal(t, PopulationSummary{
			Max:               10,
			MaxFirstIndex:     0,
			MaxIndex:          0,
			Min:               10,
			MinFirstIndex:     0,
			MinIndex:          0,
			Average:           10,
			AverageIndex:      0,
			Median:            10,
			MedianIndex:       0,
			StandardDeviation: 0.0,
			Skewness:          0.0,
			Kurtosis:          0.0,
		}, seriesList[6].Summary())
	})
	t.Run("value_null_value", func(t *testing.T) {
		assert.Equal(t, PopulationSummary{
			Max:               2,
			MaxFirstIndex:     2,
			MaxIndex:          2,
			Min:               1,
			MinFirstIndex:     0,
			MinIndex:          0,
			Average:           1.5,
			AverageIndex:      0,
			Median:            1.5,
			MedianIndex:       0,
			StandardDeviation: 0.5,
			Skewness:          0.0,
			Kurtosis:          1.0,
		}, seriesList[7].Summary())
	})
}

func BenchmarkGetSeriesYAxisCount(b *testing.B) { // benchmark used to evaluate methods for iterating the series
	nameCount := 100
	seriesList := make(LineSeriesList, nameCount)
	for i := 0; i < nameCount; i++ {
		seriesList[i] = LineSeries{}
	}

	for i := 0; i < b.N; i++ {
		_ = getSeriesYAxisCount(seriesList)
	}
}

func BenchmarkGetSeriesMinMaxSumMax(b *testing.B) { // benchmark used to evaluate methods for iterating the series
	seriesCount := 100
	seriesSize := 100
	seriesList := make(LineSeriesList, seriesCount)
	for i := 0; i < seriesCount; i++ {
		data := make([]float64, seriesSize)
		for si := 0; si < seriesSize; si++ {
			if si+1%10 == 0 {
				data[si] = GetNullValue()
			} else {
				data[si] = float64(si)
			}
		}
		seriesList[i] = LineSeries{
			Values: data,
		}
	}

	for i := 0; i < b.N; i++ {
		_, _, _, _ = getSeriesMinMaxSumMax(seriesList, 0, true)
	}
}

func BenchmarkSumSeries(b *testing.B) { // benchmark used to evaluate methods for iterating the series
	seriesCount := 100
	seriesSize := 100
	seriesList := make(LineSeriesList, seriesCount)
	for i := 0; i < seriesCount; i++ {
		seriesList[i] = LineSeries{
			Values: make([]float64, seriesSize),
		}
	}

	for i := 0; i < b.N; i++ {
		_ = seriesList.SumSeriesValues()
	}
}

func BenchmarkSeriesNames(b *testing.B) { // benchmark used to evaluate methods for iterating the series
	nameCount := 100
	seriesList := make(LineSeriesList, nameCount)
	for i := 0; i < nameCount; i++ {
		seriesList[i] = LineSeries{
			Name: strconv.Itoa(i),
		}
	}

	for i := 0; i < b.N; i++ {
		_ = seriesList.names()
	}
}

func BenchmarkGetSeriesMaxDataCount(b *testing.B) { // benchmark used to evaluate methods for iterating the series
	seriesCount := 100
	seriesList := make(LineSeriesList, seriesCount)
	for i := 0; i < seriesCount; i++ {
		seriesList[i] = LineSeries{
			Values: make([]float64, i),
		}
	}

	for i := 0; i < b.N; i++ {
		_ = getSeriesMaxDataCount(seriesList)
	}
}

func BenchmarkSeriesMarkListSplitGlobal(b *testing.B) {
	pure := NewSeriesMarkList(SeriesMarkTypeMax, SeriesMarkTypeMin, SeriesMarkTypeAverage)
	mixed := NewSeriesMarkList(SeriesMarkTypeMax, SeriesMarkTypeMin, SeriesMarkTypeAverage)
	mixed[1].Global = true

	for i := 0; i < b.N; i++ {
		_, _ = pure.splitGlobal()
		_, _ = mixed.splitGlobal()
	}
}

func BenchmarkSeriesMarkListFilterGlobal(b *testing.B) {
	pure := NewSeriesMarkList(SeriesMarkTypeMax, SeriesMarkTypeMin, SeriesMarkTypeAverage)
	mixed := NewSeriesMarkList(SeriesMarkTypeMax, SeriesMarkTypeMin, SeriesMarkTypeAverage)
	mixed[1].Global = true

	for i := 0; i < b.N; i++ {
		_ = pure.filterGlobal(false)
		_ = mixed.filterGlobal(false)
	}
}

func TestAggregateCandlestick(t *testing.T) {
	t.Parallel()

	series := CandlestickSeries{
		Data: []OHLCData{
			{Open: 100, High: 110, Low: 95, Close: 105},
			{Open: 105, High: 115, Low: 100, Close: 112},
			{Open: 112, High: 118, Low: 108, Close: 115},
			{Open: 115, High: 120, Low: 110, Close: 118},
		},
		Name:           "1-Period",
		ShowWicks:      Ptr(false),
		CandleStyle:    CandleStyleOutline,
		OpenMarkLine:   NewMarkLine(SeriesMarkTypeMax),
		CloseTrendLine: []SeriesTrendLine{{Type: SeriesTrendTypeSMA, Period: 2}},
		PatternConfig:  (&CandlestickPatternConfig{}).WithDoji(),
	}

	t.Run("factor_carries_config", func(t *testing.T) {
		aggregated := AggregateCandlestick(series, 2)

		require.Len(t, aggregated.Data, 2)
		assert.Equal(t, OHLCData{Open: 100, High: 115, Low: 95, Close: 112}, aggregated.Data[0])
		assert.Equal(t, series.Name, aggregated.Name)
		assert.Equal(t, series.ShowWicks, aggregated.ShowWicks)
		assert.Equal(t, series.CandleStyle, aggregated.CandleStyle)
		assert.Equal(t, series.OpenMarkLine, aggregated.OpenMarkLine)
		assert.Equal(t, series.CloseTrendLine, aggregated.CloseTrendLine)
		assert.Equal(t, series.PatternConfig, aggregated.PatternConfig)
	})
	t.Run("factor_below_two_unchanged", func(t *testing.T) {
		assert.Equal(t, series, AggregateCandlestick(series, 1))
	})

	null := GetNullValue()
	t.Run("invalid_middle_candle", func(t *testing.T) {
		s := CandlestickSeries{Data: []OHLCData{
			{Open: 100, High: 110, Low: 95, Close: 105},
			{Open: null, High: null, Low: null, Close: null},
			{Open: 106, High: 118, Low: 104, Close: 115},
		}}
		aggregated := AggregateCandlestick(s, 3)

		require.Len(t, aggregated.Data, 1)
		assert.Equal(t, OHLCData{Open: 100, High: 118, Low: 95, Close: 115}, aggregated.Data[0])
	})
	t.Run("invalid_first_candle", func(t *testing.T) {
		s := CandlestickSeries{Data: []OHLCData{
			{Open: math.NaN(), High: math.NaN(), Low: math.NaN(), Close: math.NaN()},
			{Open: 105, High: 115, Low: 100, Close: 112},
		}}
		aggregated := AggregateCandlestick(s, 2)

		require.Len(t, aggregated.Data, 1)
		assert.Equal(t, OHLCData{Open: 105, High: 115, Low: 100, Close: 112}, aggregated.Data[0])
	})
	t.Run("invalid_last_candle", func(t *testing.T) {
		s := CandlestickSeries{Data: []OHLCData{
			{Open: 100, High: 110, Low: 95, Close: 105},
			{Open: 105, High: 115, Low: 100, Close: 112},
			{Open: null, High: null, Low: null, Close: null},
		}}
		aggregated := AggregateCandlestick(s, 3)

		require.Len(t, aggregated.Data, 1)
		assert.Equal(t, OHLCData{Open: 100, High: 115, Low: 95, Close: 112}, aggregated.Data[0])
	})
	t.Run("all_invalid_group", func(t *testing.T) {
		s := CandlestickSeries{Data: []OHLCData{
			{Open: 100, High: 110, Low: 95, Close: 105},
			{Open: null, High: null, Low: null, Close: null},
			{Open: null, High: null, Low: null, Close: null},
		}}
		aggregated := AggregateCandlestick(s, 2)

		require.Len(t, aggregated.Data, 2)
		assert.Equal(t, OHLCData{Open: 100, High: 110, Low: 95, Close: 105}, aggregated.Data[0])
		assert.Equal(t, OHLCData{Open: null, High: null, Low: null, Close: null}, aggregated.Data[1])
	})
	t.Run("null_placeholder_values", func(t *testing.T) {
		s := CandlestickSeries{Data: []OHLCData{
			{Open: null, High: null, Low: null, Close: null},
			{Open: 105, High: 115, Low: 100, Close: 112},
		}}
		aggregated := AggregateCandlestick(s, 2)

		require.Len(t, aggregated.Data, 1)
		assert.Equal(t, OHLCData{Open: 105, High: 115, Low: 100, Close: 112}, aggregated.Data[0])
	})
	t.Run("nan_and_infinity", func(t *testing.T) {
		s := CandlestickSeries{Data: []OHLCData{
			{Open: 100, High: math.Inf(1), Low: math.Inf(-1), Close: math.NaN()},
			{Open: 105, High: 115, Low: 100, Close: 112},
		}}
		aggregated := AggregateCandlestick(s, 2)

		require.Len(t, aggregated.Data, 1)
		assert.Equal(t, OHLCData{Open: 105, High: 115, Low: 100, Close: 112}, aggregated.Data[0])
	})
	t.Run("high_low_only_candle", func(t *testing.T) {
		s := CandlestickSeries{Data: []OHLCData{
			{Open: null, High: 120, Low: 80, Close: null},
		}}
		aggregated := AggregateCandlestick(s, 2)

		require.Len(t, aggregated.Data, 1)
		assert.Equal(t, OHLCData{Open: null, High: 120, Low: 80, Close: null}, aggregated.Data[0])
	})
	t.Run("uneven_tail_group", func(t *testing.T) {
		s := CandlestickSeries{Data: []OHLCData{
			{Open: 100, High: 110, Low: 95, Close: 105},
			{Open: 105, High: 115, Low: 100, Close: 112},
			{Open: 112, High: 118, Low: 108, Close: 115},
		}}
		aggregated := AggregateCandlestick(s, 2)

		require.Len(t, aggregated.Data, 2)
		assert.Equal(t, OHLCData{Open: 100, High: 115, Low: 95, Close: 112}, aggregated.Data[0])
		assert.Equal(t, OHLCData{Open: 112, High: 118, Low: 108, Close: 115}, aggregated.Data[1])
	})
}

func TestCandlestickGenericBidirectionalConversion(t *testing.T) {
	t.Parallel()

	// Create original candlestick data with varied OHLC values
	originalData := []OHLCData{
		{Open: 100, High: 110, Low: 95, Close: 105},
		{Open: 105, High: 115, Low: 98, Close: 108},
		{Open: 108, High: 120, Low: 102, Close: 112},
		// Include invalid data to test null value handling
		{Open: GetNullValue(), High: GetNullValue(), Low: GetNullValue(), Close: GetNullValue()},
		{Open: GetNullValue(), High: 100, Low: 80, Close: GetNullValue()},
	}

	original := CandlestickSeries{
		Data:       originalData,
		YAxisIndex: 1,
		Label:      SeriesLabel{Show: Ptr(true)},
		Name:       "Test Series",
	}

	// Convert CandlestickSeries to GenericSeries
	genericList := CandlestickSeriesList{original}.ToGenericSeriesList()
	require.Len(t, genericList, 1)
	generic := genericList[0]

	// Verify the generic series has correct structure
	assert.Equal(t, ChartTypeCandlestick, generic.Type)
	assert.Equal(t, 1, generic.YAxisIndex)
	assert.Equal(t, "Test Series", generic.Name)
	assert.True(t, *generic.Label.Show)

	// Verify OHLC encoding: 4 values per candlestick
	expectedLen := len(originalData) * 4
	require.Len(t, generic.Values, expectedLen)

	// Check encoded values
	assert.InDelta(t, 100.0, generic.Values[0], 0) // First candle Open
	assert.InDelta(t, 110.0, generic.Values[1], 0) // First candle High
	assert.InDelta(t, 95.0, generic.Values[2], 0)  // First candle Low
	assert.InDelta(t, 105.0, generic.Values[3], 0) // First candle Close

	assert.InDelta(t, 105.0, generic.Values[4], 0) // Second candle Open
	assert.InDelta(t, 115.0, generic.Values[5], 0) // Second candle High
	assert.InDelta(t, 98.0, generic.Values[6], 0)  // Second candle Low
	assert.InDelta(t, 108.0, generic.Values[7], 0) // Second candle Close

	// Check null values are preserved
	assert.InDelta(t, GetNullValue(), generic.Values[12], 0) // Fourth candle Open
	assert.InDelta(t, GetNullValue(), generic.Values[13], 0) // Fourth candle High
	assert.InDelta(t, GetNullValue(), generic.Values[14], 0) // Fourth candle Low
	assert.InDelta(t, GetNullValue(), generic.Values[15], 0) // Fourth candle Close

	// Convert GenericSeries back to CandlestickSeries
	reconstructed := filterSeriesList[CandlestickSeriesList](GenericSeriesList{generic}, ChartTypeCandlestick)
	require.Len(t, reconstructed, 1)
	result := reconstructed[0]

	// Verify the result is equivalent to the original
	assert.Equal(t, original.YAxisIndex, result.YAxisIndex)
	assert.Equal(t, original.Name, result.Name)
	assert.Equal(t, original.Label.Show, result.Label.Show)
	require.Len(t, result.Data, len(original.Data))

	// Check each OHLC data point
	for i, expectedOHLC := range original.Data {
		actualOHLC := result.Data[i]
		assert.InDelta(t, expectedOHLC.Open, actualOHLC.Open, 0)
		assert.InDelta(t, expectedOHLC.High, actualOHLC.High, 0)
		assert.InDelta(t, expectedOHLC.Low, actualOHLC.Low, 0)
		assert.InDelta(t, expectedOHLC.Close, actualOHLC.Close, 0)
	}
}

func TestCandlestickGenericConversionFallback(t *testing.T) {
	t.Parallel()

	// Test fallback behavior when GenericSeries doesn't have OHLC-encoded data
	generic := GenericSeries{
		Values:     []float64{100, 105, 110}, // Not divisible by 4
		YAxisIndex: 0,
		Name:       "Test Fallback",
		Type:       ChartTypeCandlestick,
	}

	// Convert to CandlestickSeries
	reconstructed := filterSeriesList[CandlestickSeriesList](GenericSeriesList{generic}, ChartTypeCandlestick)
	require.Len(t, reconstructed, 1)
	result := reconstructed[0]

	// Should create flat OHLC data where O=H=L=C
	require.Len(t, result.Data, 3)
	for i, expectedValue := range generic.Values {
		ohlc := result.Data[i]
		assert.InDelta(t, expectedValue, ohlc.Open, 0)
		assert.InDelta(t, expectedValue, ohlc.High, 0)
		assert.InDelta(t, expectedValue, ohlc.Low, 0)
		assert.InDelta(t, expectedValue, ohlc.Close, 0)
	}
}
