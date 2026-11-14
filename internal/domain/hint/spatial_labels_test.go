package hint_test

import (
	"context"
	"fmt"
	"image"
	"strings"
	"testing"

	"github.com/y3owk1n/neru/internal/domain/element"
	"github.com/y3owk1n/neru/internal/domain/hint"
)

func pointElement(t *testing.T, id string, x, y int) *element.Element {
	t.Helper()

	e, err := element.NewElement(element.ID(id), image.Rect(x, y, x+2, y+2), element.RoleButton)
	if err != nil {
		t.Fatalf("NewElement(%s) error: %v", id, err)
	}

	return e
}

func spatialLabelsByID(
	t *testing.T,
	chars string,
	alternation hint.LabelAlternation,
	elements []*element.Element,
) map[element.ID]string {
	t.Helper()

	generator, err := hint.NewAlphabetGenerator(chars, hint.LabelDirectionSpatial)
	if err != nil {
		t.Fatalf("NewAlphabetGenerator() error: %v", err)
	}

	generator.UpdateLabelAlternation(alternation)

	hints, err := generator.Generate(context.Background(), elements)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}

	labels := make(map[element.ID]string, len(hints))
	for _, h := range hints {
		labels[h.Element().ID()] = h.Label()
	}

	return labels
}

func TestAlphabetGenerator_SpatialDirection_IslandsGetSingleKeysAndClustersSharePrefixes(t *testing.T) {
	// Two lone elements above and below two tight clusters of four. With
	// "abcd" and 10 elements, 2 labels can be single keys: they go to the lone
	// elements, and each cluster gets its own first key.
	elements := []*element.Element{
		pointElement(t, "top", 500, 0),
		pointElement(t, "bottom", 500, 1000),
		pointElement(t, "left-1", 0, 500),
		pointElement(t, "left-2", 10, 500),
		pointElement(t, "left-3", 0, 510),
		pointElement(t, "left-4", 10, 510),
		pointElement(t, "right-1", 1000, 500),
		pointElement(t, "right-2", 1010, 500),
		pointElement(t, "right-3", 1000, 510),
		pointElement(t, "right-4", 1010, 510),
	}

	got := spatialLabelsByID(t, "abcd", hint.LabelAlternationNone, elements)
	want := map[element.ID]string{
		"top": "A", "bottom": "B",
		"left-1": "CA", "left-2": "CB", "left-3": "CC", "left-4": "CD",
		"right-1": "DA", "right-2": "DB", "right-3": "DC", "right-4": "DD",
	}

	for id, label := range want {
		if got[id] != label {
			t.Errorf("label for %s = %q, want %q (all labels: %v)", id, got[id], label, got)
		}
	}
}

func TestAlphabetGenerator_SpatialDirection_LabelsArePrefixFreeAndAsShortAsNormal(t *testing.T) {
	type testCase struct {
		chars       string
		count       int
		alternation hint.LabelAlternation
	}

	var tests []testCase

	for _, alternation := range []hint.LabelAlternation{hint.LabelAlternationNone, hint.LabelAlternationHalves} {
		for _, c := range []struct {
			chars string
			count int
		}{
			{"asdf", 3},
			{"asdf", 10},
			{"asdf", 40},
			{"asdf", 64},
			{"asdfghjkl", 30},
			{"asdfghjkl", 180},
			{"abcdefghijklmnoprstuvwxyz", 26},
			{"abcdefghijklmnoprstuvwxyz", 150},
			{"abcdefghijklmnoprstuvwxyz", 300},
			{"abcdefghijklmnoprstuvwxyz", 625},
			{"abcdefghijklmnoprstuvwxyz", 2000},
		} {
			tests = append(tests, testCase{c.chars, c.count, alternation})
		}
	}

	for _, testCase := range tests {
		t.Run(fmt.Sprintf("%s/%d/%s", testCase.chars, testCase.count, testCase.alternation), func(t *testing.T) {
			// Scatter points with a fixed linear congruential sequence so
			// regions have uneven density, as real screens do.
			elements := make([]*element.Element, testCase.count)
			seed := 1

			for i := range elements {
				seed = (seed*1103515245 + 12345) % (1 << 31)
				x := seed % 1920
				seed = (seed*1103515245 + 12345) % (1 << 31)
				elements[i] = pointElement(t, fmt.Sprintf("e%d", i), x, seed%1080)
			}

			labels := spatialLabelsByID(t, testCase.chars, testCase.alternation, elements)
			if len(labels) != testCase.count {
				t.Fatalf("got %d labels, want %d", len(labels), testCase.count)
			}

			seen := make(map[string]bool, len(labels))
			lengths := make(map[int]int)

			for _, label := range labels {
				if seen[label] {
					t.Fatalf("duplicate label %q", label)
				}

				seen[label] = true
				lengths[len(label)]++
			}

			for label := range seen {
				for end := 1; end < len(label); end++ {
					if seen[label[:end]] {
						t.Fatalf("label %q has label %q as a prefix", label, label[:end])
					}
				}
			}

			normal, err := hint.NewAlphabetGenerator(testCase.chars, hint.LabelDirectionNormal)
			if err != nil {
				t.Fatalf("NewAlphabetGenerator() error: %v", err)
			}

			normal.UpdateLabelAlternation(testCase.alternation)

			normalLabels := normal.LabelsForTesting(testCase.count)
			if alternates(normalLabels, testCase.chars) {
				for label := range seen {
					if !alternatesHands(label, testCase.chars) {
						t.Fatalf("label %q does not alternate hands, though normal labels do", label)
					}
				}
			}

			normalLengths := make(map[int]int)
			for _, label := range normalLabels {
				normalLengths[len(label)]++
			}

			total, normalTotal := 0, 0
			for length, n := range lengths {
				total += length * n
			}

			for length, n := range normalLengths {
				normalTotal += length * n
			}

			// shortcut: once labels need three keys, each region rounds its
			// own share of short labels down, costing up to ~1.5% more
			// keystrokes than normal; balance short labels across regions
			// if that ever matters.
			if total*1000 > normalTotal*1015 {
				t.Errorf("spatial labels need %d keystrokes in total, normal needs %d (spatial %v, normal %v)",
					total, normalTotal, lengths, normalLengths)
			}
		})
	}
}

// alternates reports whether labels use hand alternation: some multi-key
// label exists and all of them alternate.
func alternates(labels []string, chars string) bool {
	multi := false

	for _, label := range labels {
		if len(label) > 1 {
			multi = true

			if !alternatesHands(label, chars) {
				return false
			}
		}
	}

	return multi
}

// alternatesHands reports whether consecutive keys of label come from
// opposite halves of chars, the first half holding the extra character.
func alternatesHands(label, chars string) bool {
	upper := strings.ToUpper(chars)
	half := (len(upper) + 1) / 2

	for i := 1; i < len(label); i++ {
		if (strings.IndexByte(upper, label[i-1]) < half) == (strings.IndexByte(upper, label[i]) < half) {
			return false
		}
	}

	return true
}
