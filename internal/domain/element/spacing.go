package element

import (
	"cmp"
	"image"
	"slices"
)

// DropCrowded drops every element whose center lies closer than minDist
// pixels to the center of a larger one that is kept, and returns the rest in
// their original order. Larger means a bigger bounds area, and of two the same
// size the earlier one wins. A minDist below 1 returns the elements unchanged.
//
// Elements are visited largest first and checked only against kept centers in
// the neighboring grid cells of side minDist, so the cost stays near linear
// on the thousand-plus targets a dense window yields.
func DropCrowded(elements []*Element, minDist int) []*Element {
	if minDist < 1 || len(elements) < 2 {
		return elements
	}

	order := make([]int, len(elements))
	for i := range order {
		order[i] = i
	}

	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Compare(area(elements[b].bounds), area(elements[a].bounds))
	})

	limit := minDist * minDist
	cells := make(map[image.Point][]image.Point)
	kept := make([]bool, len(elements))

	for _, idx := range order {
		center := elements[idx].Center()
		cell := image.Pt(floorDiv(center.X, minDist), floorDiv(center.Y, minDist))

		if crowded(cells, cell, center, limit) {
			continue
		}

		kept[idx] = true

		cells[cell] = append(cells[cell], center)
	}

	result := make([]*Element, 0, len(elements))

	for i, elem := range elements {
		if kept[i] {
			result = append(result, elem)
		}
	}

	return result
}

// crowded reports whether a kept center in cell or its eight neighbors lies
// closer to center than the square root of limit.
func crowded(cells map[image.Point][]image.Point, cell, center image.Point, limit int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			for _, other := range cells[cell.Add(image.Pt(dx, dy))] {
				d := center.Sub(other)
				if d.X*d.X+d.Y*d.Y < limit {
					return true
				}
			}
		}
	}

	return false
}

// floorDiv rounds toward negative infinity, so centers left of or above the
// origin on a secondary monitor still land in adjacent cells.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}

	return q
}
