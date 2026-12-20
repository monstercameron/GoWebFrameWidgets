package pages

import (
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
)

var heatColors = map[string]charts.HeatColor{
	"blue": charts.HeatColorBlue, "one": charts.HeatColorOne, "two": charts.HeatColorTwo, "three": charts.HeatColorThree, "four": charts.HeatColorFour,
}

var heatColorCode = map[string]string{
	"blue": "charts.HeatColorBlue", "one": "charts.HeatColorOne", "two": "charts.HeatColorTwo", "three": "charts.HeatColorThree", "four": "charts.HeatColorFour",
}

func gridLabelsCode(labels []string) string {
	quoted := make([]string, len(labels))
	for i, label := range labels {
		quoted[i] = strconv.Quote(label)
	}
	return "rx.Const(kit.Lits(" + strings.Join(quoted, ", ") + "))"
}

func gridCellsCode(rows [][]float64) string {
	lines := make([]string, len(rows))
	for i, row := range rows {
		values := make([]string, len(row))
		for j, value := range row {
			values[j] = strconv.FormatFloat(value, 'f', -1, 64)
		}
		lines[i] = "{" + strings.Join(values, ", ") + "}"
	}
	return "rx.Const([][]float64{" + strings.Join(lines, ", ") + "})"
}
