package element_test

import (
	"image"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	"github.com/y3owk1n/neru/internal/domain/element"
)

func makeElements(t *testing.T, rects []image.Rectangle) []*element.Element {
	t.Helper()

	elems := make([]*element.Element, len(rects))

	for idx, rect := range rects {
		elem, err := element.NewElement(element.ID(strconv.Itoa(idx)), rect, element.RoleButton)
		if err != nil {
			t.Fatalf("NewElement(%v): %v", rect, err)
		}

		elems[idx] = elem
	}

	return elems
}

func ids(elems []*element.Element) []string {
	out := make([]string, len(elems))
	for i, elem := range elems {
		out[i] = string(elem.ID())
	}

	return out
}

func TestDropCrowded(t *testing.T) {
	tests := []struct {
		name    string
		rects   []image.Rectangle
		minDist int
		want    []string
	}{
		{
			name:    "zero distance keeps everything",
			rects:   []image.Rectangle{image.Rect(0, 0, 10, 10), image.Rect(0, 0, 10, 10)},
			minDist: 0,
			want:    []string{"0", "1"},
		},
		{
			name: "smaller of a close pair goes, whatever its position",
			rects: []image.Rectangle{
				image.Rect(0, 0, 10, 10),    // center 5,5, area 100
				image.Rect(5, 0, 25, 20),    // center 15,10, area 400
				image.Rect(200, 0, 210, 10), // far away
			},
			minDist: 20,
			want:    []string{"1", "2"},
		},
		{
			name:    "exactly minDist apart both stay",
			rects:   []image.Rectangle{image.Rect(0, 0, 10, 10), image.Rect(20, 0, 30, 10)},
			minDist: 20,
			want:    []string{"0", "1"},
		},
		{
			name:    "equal size keeps the earlier one",
			rects:   []image.Rectangle{image.Rect(0, 0, 10, 10), image.Rect(3, 0, 13, 10)},
			minDist: 20,
			want:    []string{"0"},
		},
		{
			name: "a dropped element does not knock out a third",
			rects: []image.Rectangle{
				image.Rect(0, 0, 40, 40),   // center 20,20, biggest
				image.Rect(30, 10, 50, 30), // center 40,20, near the first
				image.Rect(52, 10, 68, 30), // center 60,20, near only the second
			},
			minDist: 25,
			want:    []string{"0", "2"},
		},
		{
			name:    "negative coordinates across cell boundaries",
			rects:   []image.Rectangle{image.Rect(-12, -12, -2, -2), image.Rect(-1, -1, 9, 9)},
			minDist: 20,
			want:    []string{"0"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ids(element.DropCrowded(makeElements(t, tt.rects), tt.minDist))
			if !slices.Equal(got, tt.want) {
				t.Errorf("DropCrowded() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestDropCrowded_MatchesBruteForce checks the grid lookup against comparing
// every pair, on random layouts dense enough to drop many.
func TestDropCrowded_MatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))

	for round := range 50 {
		rects := make([]image.Rectangle, 300)
		for i := range rects {
			x, y := rng.IntN(1200)-200, rng.IntN(800)-200
			rects[i] = image.Rect(x, y, x+1+rng.IntN(60), y+1+rng.IntN(30))
		}

		elems := makeElements(t, rects)
		minDist := 1 + rng.IntN(50)

		got := ids(element.DropCrowded(elems, minDist))
		want := ids(bruteForceDropCrowded(elems, minDist))

		if !slices.Equal(got, want) {
			t.Fatalf("round %d, minDist %d: grid kept %d, brute force kept %d",
				round, minDist, len(got), len(want))
		}
	}
}

func bruteForceDropCrowded(elems []*element.Element, minDist int) []*element.Element {
	area := func(e *element.Element) int { return e.Bounds().Dx() * e.Bounds().Dy() }

	order := make([]int, len(elems))
	for i := range order {
		order[i] = i
	}

	slices.SortStableFunc(order, func(a, b int) int { return area(elems[b]) - area(elems[a]) })

	kept := make([]bool, len(elems))

	for _, cur := range order {
		kept[cur] = true

		for j := range elems {
			if j == cur || !kept[j] {
				continue
			}

			d := elems[cur].Center().Sub(elems[j].Center())
			if d.X*d.X+d.Y*d.Y < minDist*minDist {
				kept[cur] = false

				break
			}
		}
	}

	var out []*element.Element

	for i, elem := range elems {
		if kept[i] {
			out = append(out, elem)
		}
	}

	return out
}
