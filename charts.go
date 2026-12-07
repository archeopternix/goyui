package yui

import (
	"slices"

	"github.com/gogpu/ui/core/linechart"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

// LineChart displays the most recent points from a bound series.
func LineChart(label string, points state.ReadonlySignal[[]float64], limit int) Component {
	return nativeFactory(func(p painters) widget.Widget {
		series := mappedSignal[[]float64, []linechart.Series]{points, func(values []float64) []linechart.Series {
			if limit > 0 && len(values) > limit {
				values = values[len(values)-limit:]
			}
			samples := make([]linechart.DataPoint, len(values))
			for i, value := range values {
				samples[i] = linechart.DataPoint{Value: value}
			}
			return []linechart.Series{{Label: label, Color: p.palette.Colors.Primary, Points: samples}}
		}}
		return linechart.New(linechart.MaxPoints(limit), linechart.YRange(0, 100), linechart.ShowGrid(true), linechart.ShowLabels(true),
			linechart.BackgroundColor(p.palette.Colors.Surface), linechart.GridColor(p.palette.Colors.Outline),
			linechart.SeriesReadonlySignal(series), linechart.PainterOpt(insetChartPainter{material3.LineChartPainter{Theme: p.material}}))
	})
}

type insetChartPainter struct{ material3.LineChartPainter }

func (p insetChartPainter) PaintChart(canvas widget.Canvas, chart linechart.PaintState) {
	const labelInset = 10
	plot := chart.PlotArea
	if chart.ShowLabels && plot.Height() > 2*labelInset {
		chart.PlotArea.Min.Y += labelInset
		chart.PlotArea.Max.Y -= labelInset
		scaleY := chart.PlotArea.Height() / plot.Height()
		mapY := func(y float32) float32 { return chart.PlotArea.Min.Y + (y-plot.Min.Y)*scaleY }
		chart.GridLines = slices.Clone(chart.GridLines)
		for i := range chart.GridLines {
			chart.GridLines[i].Y = mapY(chart.GridLines[i].Y)
		}
		chart.SeriesLines = slices.Clone(chart.SeriesLines)
		for i, source := range chart.SeriesLines {
			points := slices.Clone(source)
			for j := range points {
				points[j] = geometry.Pt(points[j].X, mapY(points[j].Y))
			}
			chart.SeriesLines[i] = points
		}
	}
	p.LineChartPainter.PaintChart(canvas, chart)
}
