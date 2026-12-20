package pages

import (
	"strings"
	"testing"
)

func TestChartIssuePresetSnippetsMatchSelectedData(t *testing.T) {
	bar := barLab()
	bar.byKey["series"].str.Set("single")
	code := checkCode(t, bar, "single bar preset")
	if !strings.Contains(code, `kit.Lits("Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun")`) {
		t.Fatalf("single-series Bar snippet does not include all seven weekday labels:\n%s", code)
	}
	bar.byKey["labels"].str.Set("none")
	code = checkCode(t, bar, "numbered bar categories")
	if strings.Contains(code, "Labels:") {
		t.Errorf("numbered Bar snippet still sets Labels:\n%s", code)
	}

	pie := pieLab()
	code = checkCode(t, pie, "traffic pie preset")
	if !strings.Contains(code, `kit.Lits("Search", "Direct", "Social", "Referral", "Email")`) || !strings.Contains(code, `[]float64{420, 310, 160, 90, 45}`) {
		t.Fatalf("traffic Pie snippet does not contain its five matching entries:\n%s", code)
	}
	pie.byKey["values"].str.Set("empty")
	code = checkCode(t, pie, "empty pie preset")
	if strings.Contains(code, "Labels:") || !strings.Contains(code, "Values: rx.Const([]float64{})") {
		t.Errorf("empty Pie snippet kept stale slices:\n%s", code)
	}

	spark := sparklabLab()
	for _, tc := range []struct {
		name string
		want int
	}{{"short", 8}, {"long", 60}, {"empty", 0}} {
		t.Run("sparkline "+tc.name, func(t *testing.T) {
			spark.byKey["values"].str.Set(tc.name)
			code := checkCode(t, spark, tc.name+" sparkline preset")
			start := strings.Index(code, "Values: rx.Const([]float64{")
			if start < 0 {
				t.Fatalf("snippet has no Values literal:\n%s", code)
			}
			start += len("Values: rx.Const([]float64{")
			end := strings.Index(code[start:], "})")
			if end < 0 {
				t.Fatalf("snippet has an unterminated Values literal:\n%s", code)
			}
			items := strings.TrimSpace(code[start : start+end])
			got := 0
			if items != "" {
				got = strings.Count(items, ",") + 1
			}
			if got != tc.want {
				t.Errorf("snippet has %d values, want %d", got, tc.want)
			}
		})
	}
}
