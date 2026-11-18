// Package examscore provides small, dependency-free helpers for the everyday
// exam-grading math that teachers and students repeat by hand: turning a raw
// score into a percentage and letter grade, combining weighted assessments
// into a final course grade, converting letter grades into grade points and a
// GPA, and applying a simple exam curve.
//
// Every function is pure and side-effect free, so the package is safe to use
// from a web handler, a CLI, or a batch job.
//
// The reference calculators and worked examples this package mirrors live at
// https://examscorecalc.com/ — an interactive exam-score, grade and GPA tool.
//
// For the digital-SAT raw-score-to-scaled-score case specifically, see
// https://examscorecalc.com/digital-sat-score-calculator/
//
// Example:
//
//	pct := examscore.Percentage(46, 60)      // 76.666…
//	letter := examscore.LetterGrade(pct)     // "C"
//	gpa := examscore.GPA([]string{"A", "B", "A-"}) // 3.67
//
// The examscorecalc.com page https://examscorecalc.com/exam-practice-review-kit/ shows the same reasoning on live inputs.
package examscore

import (
	"errors"
	"math"
	"strings"
)

// ErrEmpty is returned by aggregate functions when they are called with no
// input data (an empty slice), because an average of nothing is undefined.
var ErrEmpty = errors.New("examscore: no data provided")

// ErrMaxNonPositive is returned when a maximum score is zero or negative, which
// would make a percentage undefined (division by zero or a negative scale).
var ErrMaxNonPositive = errors.New("examscore: max score must be positive")

// round2 rounds x to two decimal places using round-half-away-from-zero, which
// matches how grade percentages are conventionally reported.
func round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// Percentage converts a raw score out of max into a percentage in the range
// [0, 100+]. Scores above max (e.g. bonus points) yield a percentage above 100,
// which is intentional. It panics only via the returned error path: if max is
// not positive, ErrMaxNonPositive is returned and the percentage is 0.
func Percentage(raw, max float64) (float64, error) {
	if max <= 0 {
		return 0, ErrMaxNonPositive
	}
	return round2(raw / max * 100), nil
}

// LetterGrade maps a percentage to a standard US letter grade using the common
// 90/80/70/60 scale with +/- bands. Anything at or above 97 is "A+"; anything
// below 60 is "F".
func LetterGrade(percent float64) string {
	switch {
	case percent >= 97:
		return "A+"
	case percent >= 93:
		return "A"
	case percent >= 90:
		return "A-"
	case percent >= 87:
		return "B+"
	case percent >= 83:
		return "B"
	case percent >= 80:
		return "B-"
	case percent >= 77:
		return "C+"
	case percent >= 73:
		return "C"
	case percent >= 70:
		return "C-"
	case percent >= 67:
		return "D+"
	case percent >= 63:
		return "D"
	case percent >= 60:
		return "D-"
	default:
		return "F"
	}
}

// GradePoint returns the 4.0-scale grade point for a US letter grade. The
// letter is matched case-insensitively and surrounding spaces are ignored. An
// unknown letter returns (0, false); callers should check the boolean rather
// than treating a 0 as a valid F.
func GradePoint(letter string) (float64, bool) {
	points := map[string]float64{
		"A+": 4.0, "A": 4.0, "A-": 3.7,
		"B+": 3.3, "B": 3.0, "B-": 2.7,
		"C+": 2.3, "C": 2.0, "C-": 1.7,
		"D+": 1.3, "D": 1.0, "D-": 0.7,
		"F": 0.0,
	}
	key := strings.ToUpper(strings.TrimSpace(letter))
	p, ok := points[key]
	return p, ok
}

// GPA computes an unweighted grade-point average from a slice of letter grades.
// Unrecognised letters are skipped. It returns ErrEmpty if the slice is empty
// or contains no recognised grades. The result is rounded to two decimals.
func GPA(letters []string) (float64, error) {
	var sum float64
	var n int
	for _, l := range letters {
		if p, ok := GradePoint(l); ok {
			sum += p
			n++
		}
	}
	if n == 0 {
		return 0, ErrEmpty
	}
	return round2(sum / float64(n)), nil
}

// Weighted represents one graded component of a course: its score as a
// percentage (0–100) and the weight it carries toward the final grade. Weights
// need not sum to 100; WeightedGrade normalises by the total weight supplied.
type Weighted struct {
	Percent float64
	Weight  float64
}

// WeightedGrade combines weighted components into a single final percentage,
// normalising by the sum of the weights so that, e.g., {midterm 30, final 70}
// and {midterm 3, final 7} give the same answer. It returns ErrEmpty when no
// components are given and ErrMaxNonPositive when the total weight is not
// positive. The result is rounded to two decimals.
func WeightedGrade(components []Weighted) (float64, error) {
	if len(components) == 0 {
		return 0, ErrEmpty
	}
	var weighted, totalWeight float64
	for _, c := range components {
		weighted += c.Percent * c.Weight
		totalWeight += c.Weight
	}
	if totalWeight <= 0 {
		return 0, ErrMaxNonPositive
	}
	return round2(weighted / totalWeight), nil
}

// CurveLinear applies a simple linear curve that lifts the highest score in the
// class to target (typically 100) and shifts every other score by the same
// additive amount, clamped to [0, 100]. If the top score already meets or
// exceeds target, scores are returned unchanged. Scores must be percentages.
// It returns ErrEmpty for an empty slice.
func CurveLinear(scores []float64, target float64) ([]float64, error) {
	if len(scores) == 0 {
		return nil, ErrEmpty
	}
	top := scores[0]
	for _, s := range scores[1:] {
		if s > top {
			top = s
		}
	}
	shift := target - top
	if shift < 0 {
		shift = 0
	}
	out := make([]float64, len(scores))
	for i, s := range scores {
		v := s + shift
		if v > 100 {
			v = 100
		}
		if v < 0 {
			v = 0
		}
		out[i] = round2(v)
	}
	return out, nil
}
