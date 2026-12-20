package pages

import "github.com/monstercameron/GoWebFrameWidgets/charts"

// scatterWeights makes a stable illustrative weight for each source point.
func scatterWeights(series []charts.Series) [][]float64 {
	weights := make([][]float64, len(series))
	for i, s := range series {
		weights[i] = make([]float64, len(s.Points))
		for j := range s.Points {
			weights[i][j] = float64(j%4 + 1)
		}
	}
	return weights
}
