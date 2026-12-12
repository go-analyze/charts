package charts

import (
	"errors"
	"math"
	"slices"

	"github.com/golang/freetype/truetype"
)

// boxGlyph is one box-and-whisker figure at a pixel position, shared with candlestick rendering.
type boxGlyph struct {
	centerX int
	width   int
	// highY and lowY are the wick extremes (highY <= lowY in screen coordinates).
	highY, lowY int
	// bodyTopY is the box top (Q3 / max(open, close)), bodyBottomY the box bottom.
	bodyTopY, bodyBottomY int
	// midY positions the optional median line across the box.
	midY        int
	drawMidLine bool
	// drawWicks controls the vertical wick segments, skipped when zero length.
	drawWicks bool
	// drawCaps controls horizontal caps at the wick ends, spanning capHalfWidth pixels.
	drawCaps     bool
	capHalfWidth int
	// bodyFill colors the box interior. A transparent fill renders hollow with bodyStroke,
	// and a degenerate (zero-height) body always draws as a single visible line.
	bodyFill   Color
	bodyStroke Color
	// midLineColor draws the median line across a filled body.
	midLineColor    Color
	wickColor       Color
	wickWidth       float64
	bodyStrokeWidth float64
}

// renderBoxGlyph draws one figure: wicks with optional end caps, the body rectangle,
// and the median line. Degenerate zero-height bodies render as a single visible line.
func renderBoxGlyph(p *Painter, g boxGlyph) {
	if g.drawWicks {
		if g.highY < g.bodyTopY { // upper wick segment
			p.LineStroke([]Point{
				{X: g.centerX, Y: g.highY},
				{X: g.centerX, Y: g.bodyTopY},
			}, g.wickColor, g.wickWidth)
		}
		if g.lowY > g.bodyBottomY { // lower wick segment
			p.LineStroke([]Point{
				{X: g.centerX, Y: g.bodyBottomY},
				{X: g.centerX, Y: g.lowY},
			}, g.wickColor, g.wickWidth)
		}
	}

	if g.drawCaps {
		capHalf := max(1, g.capHalfWidth)
		// caps mark wick ends even for zero-length segments, matching ECharts boxplot,
		// so they are never gated on the drawn segment lengths
		for _, y := range [...]int{g.highY, g.lowY} {
			p.LineStroke([]Point{
				{X: g.centerX - capHalf, Y: y},
				{X: g.centerX + capHalf, Y: y},
			}, g.wickColor, g.wickWidth)
		}
	}

	leftX := g.centerX - g.width/2
	rightX := g.centerX + g.width/2

	if g.bodyTopY == g.bodyBottomY { // degenerate body renders as a single line
		color := g.bodyFill
		if color.IsTransparent() {
			color = g.bodyStroke
		}
		p.LineStroke([]Point{
			{X: leftX, Y: g.bodyTopY},
			{X: rightX, Y: g.bodyTopY},
		}, color, 1.0)
	} else {
		p.FilledRect(leftX, g.bodyTopY, rightX, g.bodyBottomY,
			g.bodyFill, g.bodyStroke, g.bodyStrokeWidth)

		if g.drawMidLine { // median line across the box
			p.LineStroke([]Point{
				{X: leftX, Y: g.midY},
				{X: rightX, Y: g.midY},
			}, g.midLineColor, 1.0)
		}
	}
}

// glyphSlotMetrics resolves per-slot width and center for a glyph, matching bar chart
// positioning for multi-series layouts.
func glyphSlotMetrics(slotLeft, sectionWidth, seriesCount, glyphWidthPerSeries int,
	marginOpt *float64, seriesIndex int) (centerX, width int) {
	if seriesCount == 1 {
		return slotLeft + sectionWidth/2, glyphWidthPerSeries // center in the time period section
	}
	// Multiple series: use bar chart margin calculation logic
	groupMargin, glyphMargin, glyphWidth := calculateGroupMarginsAndSize(seriesCount, sectionWidth,
		glyphWidthPerSeries, resolveBarMarginPixels(marginOpt, sectionWidth))
	// Exact bar chart positioning formula: x = divideValues[j] + margin + index*(barWidth+barMargin)
	x := slotLeft + groupMargin + seriesIndex*(glyphWidth+glyphMargin)
	return x + glyphWidth/2, glyphWidth
}

// componentMarkSet pairs one named value component with its mark configuration and
// pre-captured pixel points. values extracts lazily, only when marks exist.
type componentMarkSet struct {
	markLine    SeriesMarkLine
	markPoint   SeriesMarkPoint
	trendLines  []SeriesTrendLine
	extractFunc func() []float64
	points      []Point
}

// limitToSlots truncates s to slotCount entries; chart renderers drop data beyond the category
// slots, so mark and trend inputs must ignore those extra values as well.
func limitToSlots[T any](s []T, slotCount int) []T {
	if slotCount > 0 && slotCount < len(s) {
		return s[:slotCount]
	}
	return s
}

// componentMarkStyle carries the shared styling applied to queued component marks.
type componentMarkStyle struct {
	theme               ColorPalette
	seriesColor         Color
	trendColor          Color
	font                *truetype.Font
	labelValueFormatter ValueFormatter // series.Label.ValueFormatter fallback
	chartValueFormatter ValueFormatter // chart-level ValueFormatter fallback
	axisRange           axisRange
	xValues             []int
	// slotCount bounds the rendered data points of a series; mark inputs are truncated to match.
	slotCount        int
	labelPainter     *seriesLabelPainter
	dashedTrendLines bool
}

// queueComponentMarkRenderers queues mark line, mark point, and trend line renderers for
// each component of a series, lazily extracting values only when marks exist.
func queueComponentMarkRenderers(markPointPainter *markPointPainter,
	markLinePainter *markLinePainter, trendLinePainter *trendLinePainter,
	comps []componentMarkSet, style componentMarkStyle) {
	// data beyond the rendered slots was dropped by the chart renderer; bound mark inputs to
	// the same range so trends and extremes reflect only what is drawn
	xValues := limitToSlots(style.xValues, style.slotCount)
	for _, component := range comps {
		points := limitToSlots(component.points, style.slotCount)
		var values []float64

		// Handle mark lines
		if seriesMarks := component.markLine.Lines.filterGlobal(false); len(seriesMarks) > 0 {
			if values == nil {
				values = limitToSlots(component.extractFunc(), style.slotCount)
			}
			markLineValueFormatter := getPreferredValueFormatter(component.markLine.ValueFormatter,
				style.labelValueFormatter, style.chartValueFormatter)
			markLinePainter.add(markLineRenderOption{
				fillColor:      style.seriesColor,
				fontColor:      style.theme.GetMarkTextColor(),
				strokeColor:    style.seriesColor,
				font:           style.font,
				marklines:      seriesMarks,
				seriesValues:   values,
				axisRange:      style.axisRange,
				valueFormatter: markLineValueFormatter,
			})
		}

		// Handle mark points
		if seriesMarks := component.markPoint.Points.filterGlobal(false); len(seriesMarks) > 0 {
			if values == nil {
				values = limitToSlots(component.extractFunc(), style.slotCount)
			}
			markPointValueFormatter := getPreferredValueFormatter(component.markPoint.ValueFormatter,
				style.labelValueFormatter, style.chartValueFormatter)
			markPointPainter.add(markPointRenderOption{
				fillColor:          style.seriesColor,
				font:               style.font,
				symbolSize:         component.markPoint.SymbolSize,
				points:             points,
				markpoints:         seriesMarks,
				seriesValues:       values,
				valueFormatter:     markPointValueFormatter,
				seriesLabelPainter: style.labelPainter,
			})
		}

		// Handle trend lines
		if len(component.trendLines) > 0 {
			if values == nil {
				values = limitToSlots(component.extractFunc(), style.slotCount)
			}
			trendLinePainter.add(trendLineRenderOption{
				defaultStrokeColor: style.trendColor,
				xValues:            xValues,
				seriesValues:       values,
				axisRange:          style.axisRange,
				trends:             component.trendLines,
				dashed:             style.dashedTrendLines,
			})
		}
	}
}

type boxChart struct {
	p   *Painter
	opt *BoxChartOption
}

// newBoxChart returns a box chart renderer.
func newBoxChart(p *Painter, opt BoxChartOption) *boxChart {
	return &boxChart{
		p:   p,
		opt: &opt,
	}
}

// BoxChartOption defines the options for rendering a box-and-whisker chart. Render
// the chart using Painter.BoxChart.
type BoxChartOption struct {
	// Theme specifies the colors used for the box chart.
	Theme ColorPalette
	// Padding specifies the padding around the chart.
	Padding Box
	// SeriesList provides the five-number summary data population for the chart.
	// Typically constructed using NewSeriesListBox.
	SeriesList BoxSeriesList
	// XAxis contains options for the x-axis.
	XAxis XAxisOption
	// YAxis contains options for the y-axis. At most two y-axes are supported.
	YAxis []YAxisOption
	// Title contains options for rendering the chart title.
	Title TitleOption
	// Legend contains options for the data legend.
	Legend LegendOption
	// BoxWidth sets body width ratio (0.0–1.0, default 0.8).
	BoxWidth float64
	// ShowWicks controls whether the whisker lines (wicks) are drawn (shown when nil).
	// Series-level ShowWicks overrides this. Outlier dots always render.
	ShowWicks *bool
	// WickWidth sets wick stroke width in pixels (default 1.0).
	WickWidth float64
	// ShowCaps controls horizontal caps at the wick ends (shown when nil). Caps render only
	// when wicks are shown.
	ShowCaps *bool
	// BoxMargin sets inter-series spacing ratio (0.0–1.0, auto by default).
	// Only applies with multiple box series.
	BoxMargin *float64
	// ValueFormatter formats numeric values.
	ValueFormatter ValueFormatter
}

// NewBoxOptionWithData creates a BoxChartOption from five-number summary data slices.
func NewBoxOptionWithData(data ...[]BoxData) BoxChartOption {
	seriesList := make(BoxSeriesList, len(data))
	for i, boxData := range data {
		seriesList[i] = BoxSeries{Data: boxData}
	}
	return NewBoxOptionWithSeries(seriesList...)
}

// NewBoxOptionWithSeries returns an initialized BoxChartOption with the provided Series.
func NewBoxOptionWithSeries(series ...BoxSeries) BoxChartOption {
	seriesList := BoxSeriesList(slices.Clone(series))
	return BoxChartOption{
		SeriesList:     seriesList,
		Padding:        defaultPadding,
		Theme:          GetDefaultTheme(),
		YAxis:          make([]YAxisOption, getSeriesYAxisCount(seriesList)),
		ValueFormatter: defaultValueFormatter,
		BoxWidth:       0.8, // Default 80% of available space
		WickWidth:      1.0,
	}
}

func (b *boxChart) renderChart(result *defaultRenderResult) (Box, error) {
	p := b.p
	opt := b.opt
	seriesList := opt.SeriesList
	if seriesList.len() == 0 {
		result.renderNoData(opt.Theme)
		return p.box, nil
	}
	seriesPainter := result.seriesPainter

	// Find maximum data count across all series
	maxDataCount := getSeriesMaxDataCount(seriesList)
	if maxDataCount == 0 {
		result.renderNoData(opt.Theme)
		return p.box, nil
	}
	width := seriesPainter.Width()
	if width <= 0 {
		return BoxZero, errors.New("invalid painter width")
	}
	seriesCount := seriesList.len()

	// Calculate box width using BoxWidth ratio (default 80%)
	boxWidthRatio := opt.BoxWidth
	if boxWidthRatio <= 0 {
		boxWidthRatio = 0.8 // Default 80% of available space
	} else if boxWidthRatio > 1 {
		boxWidthRatio = 1
	}
	groupBoxWidth := int(float64(width) * boxWidthRatio / float64(maxDataCount))
	if groupBoxWidth < 1 {
		groupBoxWidth = 1
	}

	// Calculate boxWidthPerSeries for body rendering
	boxWidthPerSeries := groupBoxWidth / seriesCount
	if boxWidthPerSeries < 1 {
		boxWidthPerSeries = 1
	}

	showCaps := !flagIs(false, opt.ShowCaps)

	// Use autoDivide for positioning
	divideValues := result.categoryAxisRange.autoDivide()

	// Center positions for each series index
	seriesCenterValues := make([][]int, seriesList.len())

	// render list must start with the markPointPainter, as it can influence label painters (if enabled)
	markPointPainter := newMarkPointPainter(seriesPainter)
	markLinePainter := newMarkLinePainter(seriesPainter)
	trendLinePainter := newTrendLinePainter(seriesPainter)
	rendererList := []renderer{markPointPainter, markLinePainter, trendLinePainter}

	seriesNames := seriesList.names()

	// Store points and label painters for each series
	seriesMinPoints := make([][]Point, seriesList.len())
	seriesQ1Points := make([][]Point, seriesList.len())
	seriesMedianPoints := make([][]Point, seriesList.len())
	seriesQ3Points := make([][]Point, seriesList.len())
	seriesMaxPoints := make([][]Point, seriesList.len())
	allLabelPainters := make([]*seriesLabelPainter, seriesList.len())

	// Render each series
	for seriesIndex := 0; seriesIndex < seriesList.len(); seriesIndex++ {
		series := seriesList.getSeries(seriesIndex).(*BoxSeries)

		// Bounds check for Y axis index to prevent panic
		if series.YAxisIndex >= len(result.valueAxisRanges) {
			return BoxZero, errors.New("box series YAxisIndex out of bounds")
		}
		yRange := result.valueAxisRanges[series.YAxisIndex]

		var labelPainter *seriesLabelPainter
		if flagIs(true, series.Label.Show) {
			labelPainter = newSeriesLabelPainter(seriesPainter, seriesNames, series.Label, opt.Theme, opt.Padding.Right)
			rendererList = append(rendererList, labelPainter)
		}
		allLabelPainters[seriesIndex] = labelPainter

		seriesThemeIndex := seriesIndex
		if series.absThemeIndex != nil {
			seriesThemeIndex = *series.absThemeIndex
		}
		seriesColor := opt.Theme.GetSeriesColor(seriesThemeIndex)

		showWicks := !flagIs(false, opt.ShowWicks)
		if series.ShowWicks != nil {
			showWicks = *series.ShowWicks
		}
		wickWidth := opt.WickWidth
		if wickWidth <= 0 {
			wickWidth = 1.0
		}

		// Initialize point arrays for all box values for this series
		seriesMinPoints[seriesIndex] = make([]Point, len(series.Data))
		seriesQ1Points[seriesIndex] = make([]Point, len(series.Data))
		seriesMedianPoints[seriesIndex] = make([]Point, len(series.Data))
		seriesQ3Points[seriesIndex] = make([]Point, len(series.Data))
		seriesMaxPoints[seriesIndex] = make([]Point, len(series.Data))
		seriesCenterValues[seriesIndex] = make([]int, len(series.Data))
		// Render each box in this series, bounded by the category slots so extra boxes are
		// dropped rather than stacked into the last slot
		for j, box := range series.Data {
			if j >= result.categoryAxisRange.divideCount {
				break
			}
			// center boxes in each category section
			sectionWidth := divideValues[j+1] - divideValues[j]

			centerX, glyphWidth := glyphSlotMetrics(divideValues[j], sectionWidth,
				seriesCount, boxWidthPerSeries, opt.BoxMargin, seriesIndex)
			seriesCenterValues[seriesIndex][j] = centerX

			if !validateBoxData(box) { // if invalid mark as null and skip
				// Mark all box points as invalid
				invalidPoint := Point{X: centerX, Y: math.MaxInt32}
				seriesMinPoints[seriesIndex][j] = invalidPoint
				seriesQ1Points[seriesIndex][j] = invalidPoint
				seriesMedianPoints[seriesIndex][j] = invalidPoint
				seriesQ3Points[seriesIndex][j] = invalidPoint
				seriesMaxPoints[seriesIndex][j] = invalidPoint
				continue
			}

			highY := yRange.getRestHeight(box.Max)
			lowY := yRange.getRestHeight(box.Min)
			q1Y := yRange.getRestHeight(box.Q1)
			q3Y := yRange.getRestHeight(box.Q3)
			medianY := yRange.getRestHeight(box.Median)

			renderBoxGlyph(seriesPainter, boxGlyph{
				centerX:         centerX,
				width:           glyphWidth,
				highY:           highY,
				lowY:            lowY,
				bodyTopY:        q3Y,
				bodyBottomY:     q1Y,
				midY:            medianY,
				drawMidLine:     true,
				drawWicks:       showWicks,
				drawCaps:        showCaps && showWicks, // caps only accompany wick lines
				capHalfWidth:    glyphWidth / 4,
				bodyFill:        seriesColor,
				bodyStroke:      seriesColor,
				midLineColor:    opt.Theme.GetBackgroundColor(), // contrast against the solid body
				wickColor:       seriesColor,
				wickWidth:       wickWidth,
				bodyStrokeWidth: 0.0,
			})

			// Draw outlier dots outside the whiskers
			var outlierPoints []Point
			for _, outlier := range box.Outliers {
				if !isValidExtent(outlier) {
					continue
				}
				outlierPoints = append(outlierPoints, Point{
					X: centerX,
					Y: yRange.getRestHeight(outlier),
				})
			}
			if len(outlierPoints) > 0 {
				seriesPainter.Dots(outlierPoints, seriesColor, seriesColor, 1, defaultDotWidth)
			}

			// Store points for all box values for mark points
			seriesMinPoints[seriesIndex][j] = Point{X: centerX, Y: lowY}
			seriesQ1Points[seriesIndex][j] = Point{X: centerX, Y: q1Y}
			seriesMedianPoints[seriesIndex][j] = Point{X: centerX, Y: medianY}
			seriesQ3Points[seriesIndex][j] = Point{X: centerX, Y: q3Y}
			seriesMaxPoints[seriesIndex][j] = Point{X: centerX, Y: highY}

			// Add label if enabled (labels default to the median value)
			if labelPainter != nil {
				labelPainter.Add(labelValue{
					index:     seriesIndex, // series index selects the series name, dataIndex the box
					dataIndex: j,
					value:     box.Median,
					x:         centerX,
					y:         medianY,
					fontStyle: series.Label.FontStyle,
					offset:    series.Label.Offset,
				})
			}
		}
	}

	// Handle mark lines, mark points, and trend lines for each series and box component
	for seriesIndex := 0; seriesIndex < seriesList.len(); seriesIndex++ {
		series := seriesList.getSeries(seriesIndex).(*BoxSeries)
		yRange := result.valueAxisRanges[series.YAxisIndex]
		seriesThemeIndex := seriesIndex
		if series.absThemeIndex != nil {
			seriesThemeIndex = *series.absThemeIndex
		}

		boxComponents := []componentMarkSet{
			{
				markLine:    series.MinMarkLine,
				markPoint:   series.MinMarkPoint,
				trendLines:  series.MinTrendLine,
				extractFunc: series.ExtractMinValues,
				points:      seriesMinPoints[seriesIndex],
			},
			{
				markLine:    series.Q1MarkLine,
				markPoint:   series.Q1MarkPoint,
				trendLines:  series.Q1TrendLine,
				extractFunc: series.ExtractQ1Values,
				points:      seriesQ1Points[seriesIndex],
			},
			{
				markLine:    series.MedianMarkLine,
				markPoint:   series.MedianMarkPoint,
				trendLines:  series.MedianTrendLine,
				extractFunc: series.ExtractMedianValues,
				points:      seriesMedianPoints[seriesIndex],
			},
			{
				markLine:    series.Q3MarkLine,
				markPoint:   series.Q3MarkPoint,
				trendLines:  series.Q3TrendLine,
				extractFunc: series.ExtractQ3Values,
				points:      seriesQ3Points[seriesIndex],
			},
			{
				markLine:    series.MaxMarkLine,
				markPoint:   series.MaxMarkPoint,
				trendLines:  series.MaxTrendLine,
				extractFunc: series.ExtractMaxValues,
				points:      seriesMaxPoints[seriesIndex],
			},
		}

		queueComponentMarkRenderers(markPointPainter, markLinePainter, trendLinePainter,
			boxComponents, componentMarkStyle{
				theme:               opt.Theme,
				seriesColor:         opt.Theme.GetSeriesColor(seriesThemeIndex),
				trendColor:          opt.Theme.GetSeriesTrendColor(seriesThemeIndex),
				font:                getPreferredFont(series.Label.FontStyle.Font),
				labelValueFormatter: series.Label.ValueFormatter,
				chartValueFormatter: opt.ValueFormatter,
				axisRange:           yRange,
				xValues:             seriesCenterValues[seriesIndex],
				slotCount:           min(len(series.Data), result.categoryAxisRange.divideCount),
				labelPainter:        allLabelPainters[seriesIndex],
				dashedTrendLines:    false, // Default for box charts
			})
	}

	if err := doRender(rendererList...); err != nil {
		return BoxZero, err
	}
	return p.box, nil
}

func (b *boxChart) Render() (Box, error) {
	p := b.p
	opt := b.opt
	if opt.Theme == nil {
		opt.Theme = getPreferredTheme(p.theme)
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
	if err != nil {
		return BoxZero, err
	}
	return b.renderChart(renderResult)
}
