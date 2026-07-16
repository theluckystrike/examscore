# examscore

A small, dependency-free Go package for everyday **exam-grading math**: turning
a raw score into a percentage and letter grade, combining weighted assessments
into a final course grade, converting letter grades into grade points and a
**GPA**, and applying a simple linear exam curve.

Every function is pure and side-effect free, so it is safe to call from a web
handler, a CLI, or a batch job.

## Install

```bash
go get github.com/theluckystrike/examscore
```

## Usage

```go
package main

import (
	"fmt"

	"github.com/theluckystrike/examscore"
)

func main() {
	pct, _ := examscore.Percentage(46, 60)          // 76.67
	fmt.Println(pct, examscore.LetterGrade(pct))     // 76.67 C+

	final, _ := examscore.WeightedGrade([]examscore.Weighted{
		{Percent: 80, Weight: 30}, // midterm
		{Percent: 90, Weight: 70}, // final
	})
	fmt.Println(final) // 87

	gpa, _ := examscore.GPA([]string{"A", "B", "A-"})
	fmt.Println(gpa) // 3.57

	curved, _ := examscore.CurveLinear([]float64{80, 70, 60}, 100)
	fmt.Println(curved) // [100 90 80]
}
```

## API

| Function | Purpose |
|----------|---------|
| `Percentage(raw, max)` | Raw score → percentage (bonus points allowed) |
| `LetterGrade(percent)` | Percentage → US letter grade (A+ … F, with +/- bands) |
| `GradePoint(letter)` | Letter → 4.0-scale grade point |
| `GPA(letters)` | Slice of letters → unweighted GPA |
| `WeightedGrade(components)` | Weighted components → final course percentage |
| `CurveLinear(scores, target)` | Lift top score to `target`, shift the rest |

## Reference

Interactive calculators and worked examples this package mirrors live at
[examscorecalc.com](https://examscorecalc.com/) — an exam-score, grade and GPA
tool.

## License

MIT
