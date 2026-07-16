package examscore

import (
	"errors"
	"math"
	"testing"
)

func almost(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestPercentage(t *testing.T) {
	cases := []struct {
		raw, max, want float64
	}{
		{46, 60, 76.67},
		{60, 60, 100},
		{0, 100, 0},
		{63, 90, 70},
		{75, 50, 150}, // bonus points -> over 100 by design
	}
	for _, c := range cases {
		got, err := Percentage(c.raw, c.max)
		if err != nil {
			t.Fatalf("Percentage(%.0f,%.0f) unexpected err: %v", c.raw, c.max, err)
		}
		if !almost(got, c.want) {
			t.Errorf("Percentage(%.0f,%.0f)=%.2f want %.2f", c.raw, c.max, got, c.want)
		}
	}
	if _, err := Percentage(50, 0); !errors.Is(err, ErrMaxNonPositive) {
		t.Errorf("Percentage with zero max: got err %v want ErrMaxNonPositive", err)
	}
	if _, err := Percentage(50, -10); !errors.Is(err, ErrMaxNonPositive) {
		t.Errorf("Percentage with negative max: got err %v want ErrMaxNonPositive", err)
	}
}

func TestLetterGrade(t *testing.T) {
	cases := []struct {
		pct  float64
		want string
	}{
		{100, "A+"}, {97, "A+"}, {95, "A"}, {90, "A-"},
		{88, "B+"}, {85, "B"}, {80, "B-"},
		{78, "C+"}, {73, "C"}, {70, "C-"},
		{68, "D+"}, {63, "D"}, {60, "D-"},
		{59.99, "F"}, {0, "F"},
	}
	for _, c := range cases {
		if got := LetterGrade(c.pct); got != c.want {
			t.Errorf("LetterGrade(%.2f)=%q want %q", c.pct, got, c.want)
		}
	}
}

func TestGradePoint(t *testing.T) {
	if p, ok := GradePoint("A-"); !ok || !almost(p, 3.7) {
		t.Errorf("GradePoint(A-)=%.2f,%v want 3.7,true", p, ok)
	}
	if p, ok := GradePoint(" b+ "); !ok || !almost(p, 3.3) {
		t.Errorf("GradePoint(' b+ ') trimming/case: %.2f,%v want 3.3,true", p, ok)
	}
	if _, ok := GradePoint("Z"); ok {
		t.Errorf("GradePoint(Z) should be unknown")
	}
}

func TestGPA(t *testing.T) {
	got, err := GPA([]string{"A", "B", "A-"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !almost(got, 3.57) { // (4.0+3.0+3.7)/3 = 3.5666...
		t.Errorf("GPA=%.2f want 3.57", got)
	}
	// unknown grades are skipped
	got, err = GPA([]string{"A", "???", "F"})
	if err != nil || !almost(got, 2.0) {
		t.Errorf("GPA with skip=%.2f,%v want 2.00,nil", got, err)
	}
	if _, err := GPA(nil); !errors.Is(err, ErrEmpty) {
		t.Errorf("GPA(nil): got %v want ErrEmpty", err)
	}
	if _, err := GPA([]string{"foo", "bar"}); !errors.Is(err, ErrEmpty) {
		t.Errorf("GPA(all-unknown): got %v want ErrEmpty", err)
	}
}

func TestWeightedGrade(t *testing.T) {
	// midterm 30% @ 80, final 70% @ 90 -> 87
	got, err := WeightedGrade([]Weighted{{80, 30}, {90, 70}})
	if err != nil || !almost(got, 87) {
		t.Errorf("WeightedGrade=%.2f,%v want 87.00,nil", got, err)
	}
	// same ratios expressed as 3/7 must give the same result
	got2, _ := WeightedGrade([]Weighted{{80, 3}, {90, 7}})
	if !almost(got, got2) {
		t.Errorf("weight normalisation: %.2f != %.2f", got, got2)
	}
	if _, err := WeightedGrade(nil); !errors.Is(err, ErrEmpty) {
		t.Errorf("WeightedGrade(nil): got %v want ErrEmpty", err)
	}
	if _, err := WeightedGrade([]Weighted{{80, 0}}); !errors.Is(err, ErrMaxNonPositive) {
		t.Errorf("WeightedGrade zero total weight: got %v want ErrMaxNonPositive", err)
	}
}

func TestCurveLinear(t *testing.T) {
	// top is 80 -> shift +20 to reach 100, clamp at 100
	out, err := CurveLinear([]float64{80, 70, 60}, 100)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	want := []float64{100, 90, 80}
	for i := range want {
		if !almost(out[i], want[i]) {
			t.Errorf("CurveLinear[%d]=%.2f want %.2f", i, out[i], want[i])
		}
	}
	// already at/above target -> unchanged
	out, _ = CurveLinear([]float64{100, 95}, 100)
	if !almost(out[0], 100) || !almost(out[1], 95) {
		t.Errorf("CurveLinear no-op failed: %v", out)
	}
	if _, err := CurveLinear(nil, 100); !errors.Is(err, ErrEmpty) {
		t.Errorf("CurveLinear(nil): got %v want ErrEmpty", err)
	}
}

// TestSATPercentileAnchor sanity-checks the percentage math against the SAT
// total-score distribution shipped with this project: a 1200 out of the 1600
// maximum is 75% of the scale, which is a plausible mid-upper band.
func TestSATPercentileAnchor(t *testing.T) {
	pct, err := Percentage(1200, 1600)
	if err != nil || !almost(pct, 75) {
		t.Fatalf("SAT 1200/1600=%.2f,%v want 75.00,nil", pct, err)
	}
	if g := LetterGrade(pct); g != "C" {
		t.Errorf("LetterGrade(75)=%q want C", g)
	}
}
