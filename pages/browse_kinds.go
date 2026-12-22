package pages

// The categories of the Controls and Charts pages. The Widgets page keeps its
// own, which each widget lab sets through widgetLab. A lab stores its category
// in lab.category; withKinds sets it from these tables so that the lab files
// stay as they are.

var controlKinds = []string{"all", "action", "text", "choice", "selection", "range", "display"}

var controlKindOf = map[string]string{
	"signaturepad": "text", "timezoneselect": "choice", "button": "action", "link": "action", "chip": "action",
	"textfield": "text", "search": "text", "number": "text", "duration": "text", "currency": "text", "money": "display", "maskedinput": "text", "date": "text", "color": "text", "file": "text", "pin": "text",
	"segmented": "choice", "radio": "choice", "select": "choice", "combobox": "choice",
	"checkbox": "selection", "switch": "selection", "checkgroup": "selection", "multiselect": "selection", "toggle": "selection",
	"slider": "range", "range": "range", "rating": "range",
	"progress": "display", "meter": "display", "kbd": "display", "disclosure": "display", "fieldset": "display", "image": "display", "relativetime": "display",
}

var chartKinds = []string{"all", "trend", "comparison", "whole", "distribution", "value"}

var chartKindOf = map[string]string{
	"line": "trend", "area": "trend", "sparkline": "trend", "combo": "trend", "candlestick": "trend", "rangeband": "trend",
	"sankey": "whole", "treemap": "whole", "sharebar": "whole", "waterfall": "comparison", "boxplot": "distribution",
	"bar": "comparison", "radar": "comparison", "funnel": "comparison",
	"pie":       "whole",
	"histogram": "distribution", "scatter": "distribution", "heatmap": "distribution",
	"gauge": "value",
}
