package charts

import (
	"math"
	"strconv"
	"strings"

	"github.com/go-analyze/charts/chartdraw"
)

// Ptr is a helper function for building config options that reference pointers.
func Ptr[T any](val T) *T {
	return &val
}

// flagIs returns true if the flag is not-nil and matches the comparison argument.
func flagIs(is bool, flag *bool) bool {
	if flag == nil {
		return false
	}
	return *flag == is
}

// quantile returns the linear-interpolated percentile of a sorted slice.
func quantile(sorted []float64, p float64) float64 {
	if len(sorted) == 1 {
		return sorted[0]
	}
	pos := p * float64(len(sorted)-1)
	lower := int(math.Floor(pos))
	upper := int(math.Ceil(pos))
	if lower == upper {
		return sorted[lower]
	}
	return sorted[lower] + (sorted[upper]-sorted[lower])*(pos-float64(lower))
}

func ceilFloatToInt(value float64) int {
	if value >= float64(math.MaxInt) {
		return math.MaxInt
	} else if value <= float64(math.MinInt) {
		return math.MinInt
	}

	i := int(value)
	if value == float64(i) {
		return i
	}
	return i + 1
}

func getDefaultInt(value, defaultValue int) int {
	if value == 0 {
		return defaultValue
	}
	return value
}

func autoDivide(max, size int) []int {
	unit := float64(max) / float64(size)

	values := make([]int, size+1)
	for i := 0; i < size+1; i++ {
		if i == size {
			values[i] = max
		} else {
			values[i] = int(float64(i) * unit)
		}
	}
	return values
}

func autoDivideSpans(max, size int, spans []int) []int {
	values := autoDivide(max, size)
	// re-merge
	if len(spans) != 0 {
		newValues := make([]int, len(spans)+1)
		newValues[0] = 0
		var end int
		for index, v := range spans {
			end += v
			newValues[index+1] = values[end]
		}
		values = newValues
	}
	return values
}

// mapSlice applies conversion to each element of slice, returning a new slice.
func mapSlice[T any, R any](slice []T, conversion func(T) R) []R {
	result := make([]R, 0, len(slice))
	for _, item := range slice {
		result = append(result, conversion(item))
	}
	return result
}

// SliceToFloat64 converts a slice of arbitrary types to float64 using the provided conversion function.
func SliceToFloat64[T any](slice []T, conversion func(T) float64) []float64 {
	return mapSlice(slice, conversion)
}

// IntSliceToFloat64 converts an int slice to a float64 slice for use in charts.
func IntSliceToFloat64(slice []int) []float64 {
	return mapSlice(slice, func(i int) float64 { return float64(i) })
}

func sliceMaxLen[T any](values ...[]T) int {
	result := 0
	for _, slice := range values {
		result = max(result, len(slice))
	}
	return result
}

func parseFlexibleValue(value string, percentTotal float64) (float64, error) {
	if percentStr, ok := strings.CutSuffix(value, "%"); ok {
		percent, err := strconv.ParseFloat(percentStr, 64)
		if err != nil {
			return 0, err
		}
		return (percent / 100.0) * percentTotal, nil
	} else {
		return strconv.ParseFloat(value, 64)
	}
}

const kValue = float64(1000)
const mValue = kValue * kValue
const gValue = mValue * kValue
const tValue = gValue * kValue

// DegreesToRadians returns degrees as radians.
func DegreesToRadians(degrees float64) float64 {
	return chartdraw.DegreesToRadians(degrees)
}

// RadiansToDegrees translates a radian value to a degree value.
func RadiansToDegrees(value float64) float64 {
	return chartdraw.RadiansToDegrees(value)
}

// normalizeAngle brings the angle into the range [0, 2π).
func normalizeAngle(radians float64) float64 {
	radians = math.Mod(radians, _2pi)
	if radians < 0 {
		radians += _2pi
	}
	return radians
}

// FormatValueHumanizeShort formats a value with specified precision and comma separators.
// Values over 1,000 are shortened with k, M, G, T suffixes.
func FormatValueHumanizeShort(value float64, decimals int, ensureTrailingZeros bool) string {
	// Handle negative values by delegating to the positive case and then re-applying the sign
	if value < 0 {
		return "-" + FormatValueHumanizeShort(-value, decimals, ensureTrailingZeros)
	}

	// Decide on the unit after rounding, so that 999,999 becomes 1M and not 1,000k
	multiplier := math.Pow(10, float64(max(decimals, 0)))
	reaches := func(unit float64) bool {
		return value >= unit || math.Round(value/(unit/kValue)*multiplier)/multiplier >= kValue
	}

	if reaches(tValue) {
		return FormatValueHumanize(value/tValue, decimals, ensureTrailingZeros) + "T"
	} else if reaches(gValue) {
		return FormatValueHumanize(value/gValue, decimals, ensureTrailingZeros) + "G"
	} else if reaches(mValue) {
		return FormatValueHumanize(value/mValue, decimals, ensureTrailingZeros) + "M"
	} else if reaches(kValue) {
		return FormatValueHumanize(value/kValue, decimals, ensureTrailingZeros) + "k"
	} else {
		return FormatValueHumanize(value, decimals, ensureTrailingZeros)
	}
}

// FormatValueHumanize formats a value with specified precision and comma separators.
func FormatValueHumanize(value float64, decimals int, ensureTrailingZeros bool) string {
	if decimals < 0 {
		decimals = 0
	}
	multiplier := math.Pow(10, float64(decimals))
	roundedValue := math.Round(value*multiplier) / multiplier
	if roundedValue == 0 {
		// normalize negative zero so it never renders as "-0"
		if ensureTrailingZeros && decimals > 0 {
			return "0." + strings.Repeat("0", decimals)
		}
		return "0"
	}
	if math.IsNaN(roundedValue) || math.IsInf(roundedValue, 0) {
		return strconv.FormatFloat(roundedValue, 'f', -1, 64)
	}

	// shortest form avoids exposing binary noise at high precision
	s := strconv.FormatFloat(roundedValue, 'f', -1, 64)
	intPart, frac := s, ""
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		intPart, frac = s[:dot], s[dot+1:]
	}
	fracLen := len(frac)
	if fracLen > decimals {
		frac = frac[:decimals]
	}
	if len(intPart) <= 3 && fracLen <= decimals && (!ensureTrailingZeros || fracLen == decimals) {
		return s
	}
	sign := ""
	if intPart[0] == '-' {
		sign, intPart = "-", intPart[1:]
	}

	var b strings.Builder
	b.Grow(len(s) + len(intPart)/3 + 1 + decimals)
	b.WriteString(sign)
	first := len(intPart) % 3
	if first == 0 {
		first = 3
	}
	b.WriteString(intPart[:first])
	for i := first; i < len(intPart); i += 3 {
		b.WriteByte(',')
		b.WriteString(intPart[i : i+3])
	}
	if decimals > 0 && (frac != "" || ensureTrailingZeros) {
		b.WriteByte('.')
		b.WriteString(frac)
		if ensureTrailingZeros {
			for range decimals - len(frac) {
				b.WriteByte('0')
			}
		}
	}
	return b.String()
}

// formatFloatCompact formats a float with at most digits decimal places,
// stripping trailing zeros.
func formatFloatCompact(num float64, digits int) string {
	s := strconv.FormatFloat(num, 'f', 6, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 && digits < len(s)-i-1 {
		s = s[:i+1+max(digits, 0)]
	}
	return strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
}

func getPolygonPointAngles(sides int) []float64 {
	angles := make([]float64, sides)
	for i := 0; i < sides; i++ {
		angle := 2*math.Pi/float64(sides)*float64(i) - (math.Pi / 2)
		angles[i] = angle
	}
	return angles
}

func getPolygonPoint(center Point, radius, angle float64) Point {
	x := center.X + int(radius*math.Cos(angle))
	y := center.Y + int(radius*math.Sin(angle))
	return Point{X: x, Y: y}
}

func getPolygonPoints(center Point, radius float64, sides int) []Point {
	points := make([]Point, sides)
	for i, angle := range getPolygonPointAngles(sides) {
		points[i] = getPolygonPoint(center, radius, angle)
	}
	return points
}
