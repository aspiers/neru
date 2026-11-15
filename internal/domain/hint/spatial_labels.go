package hint

import (
	"cmp"
	"image"
	"slices"

	"github.com/y3owk1n/neru/internal/domain/element"
)

// spatialLabels returns one label per element, aligned with elements, so that
// labels sharing a first character cover one compact screen region. It keeps
// as many single-character labels as the normal direction, but gives them to
// the elements farthest from any other, where a one-key label is easiest to
// spot. The labels are prefix-free. With alternate set, each key comes from
// the other hand to the key before it, as in computeLabelsAlternatingNormal.
func spatialLabels(elements []*element.Element, chars []rune, alternate bool) []string {
	points := make([]image.Point, len(elements))
	for i, e := range elements {
		points[i] = e.Center()
	}

	members := make([]int, len(elements))
	for i := range members {
		members[i] = i
	}

	keys := make([]int, len(chars))
	for i := range keys {
		keys[i] = i
	}

	next := func(int) []int { return keys }
	if alternate {
		next = func(last int) []int {
			low, high := handRange(1-handOf(last, len(chars)), len(chars))

			return keys[low:high]
		}
	}

	labels := make([]string, len(elements))
	labelRegion(points, members, chars, keys, next, "", labels)

	return labels
}

// labelRegion labels the points in members, each label being prefix followed
// by one of keys, and next gives the keys that may follow a key. It reorders
// members in place.
func labelRegion(
	points []image.Point,
	members []int,
	chars []rune,
	keys []int,
	next func(last int) []int,
	prefix string,
	labels []string,
) {
	if len(members) <= len(keys) {
		sortReadingOrder(points, members)

		for i, member := range members {
			labels[member] = prefix + string(chars[keys[i]])
		}

		return
	}

	// Labels need depth more keys after this one; only at depth 1 can some
	// keys stay single-key labels.
	depth := 1
	for capacityAt(keys, depth, next) < len(members) {
		depth++
	}

	singles := 0
	if depth == 1 {
		singles = singleKeyCount(len(members), keys, next)
	}

	if singles > 0 {
		sortByIsolation(points, members)
		sortReadingOrder(points, members[:singles])

		for i, member := range members[:singles] {
			labels[member] = prefix + string(chars[keys[i]])
		}
	}

	prefixKeys := keys[singles:]

	capacities := make([]int, len(prefixKeys))
	for i, key := range prefixKeys {
		capacities[i] = subtreeCapacity(key, depth, next)
	}

	regions := splitRegions(points, members[singles:], capacities)
	for i, region := range regions {
		key := prefixKeys[i]
		labelRegion(points, region, chars, next(key), next, prefix+string(chars[key]), labels)
	}
}

// singleKeyCount returns how many of keys can stay single-key labels while the
// rest, each followed by one more key, still label count elements. It is the
// greedy choice of computeLabelsNormal, and zero when even expanding every key
// leaves too few labels, so that regions recurse to longer labels.
func singleKeyCount(count int, keys []int, next func(last int) []int) int {
	capacity := 0

	for singles := len(keys) - 1; singles >= 0; singles-- {
		capacity += len(next(keys[singles]))
		if count-singles <= capacity {
			return singles
		}
	}

	return 0
}

// capacityAt is how many labels keys hold when each is followed by exactly
// depth more keys.
func capacityAt(keys []int, depth int, next func(last int) []int) int {
	total := 0
	for _, key := range keys {
		total += subtreeCapacity(key, depth, next)
	}

	return total
}

// subtreeCapacity is how many labels of exactly depth more keys can follow
// key.
func subtreeCapacity(key, depth int, next func(last int) []int) int {
	if depth == 0 {
		return 1
	}

	total := 0
	for _, following := range next(key) {
		total += subtreeCapacity(following, depth-1, next)
	}

	return total
}

// sortByIsolation orders members by distance to their nearest neighbour,
// farthest first, breaking ties by reading order so labels are deterministic.
func sortByIsolation(points []image.Point, members []int) {
	nearest := make(map[int]int, len(members))

	for _, a := range members {
		best := -1

		for _, b := range members {
			if a == b {
				continue
			}

			d := points[a].Sub(points[b])
			if dist := d.X*d.X + d.Y*d.Y; best < 0 || dist < best {
				best = dist
			}
		}

		nearest[a] = best
	}

	slices.SortStableFunc(members, func(a, b int) int {
		if c := cmp.Compare(nearest[b], nearest[a]); c != 0 {
			return c
		}

		return compareReadingOrder(points[a], points[b])
	})
}

// splitRegions cuts members into one group per capacity, sized in proportion
// to the capacities, by repeatedly halving across the longer side of their
// bounding box, so each group is a compact region. Groups come out top to
// bottom, left to right.
func splitRegions(points []image.Point, members []int, capacities []int) [][]int {
	if len(capacities) <= 1 {
		return [][]int{members}
	}

	if len(members) == 0 {
		return make([][]int, len(capacities))
	}

	minPt, maxPt := points[members[0]], points[members[0]]
	for _, m := range members[1:] {
		minPt = image.Pt(min(minPt.X, points[m].X), min(minPt.Y, points[m].Y))
		maxPt = image.Pt(max(maxPt.X, points[m].X), max(maxPt.Y, points[m].Y))
	}

	if maxPt.Y-minPt.Y >= maxPt.X-minPt.X {
		sortReadingOrder(points, members)
	} else {
		slices.SortStableFunc(members, func(a, b int) int {
			return cmp.Or(cmp.Compare(points[a].X, points[b].X), cmp.Compare(points[a].Y, points[b].Y))
		})
	}

	first := len(capacities) / 2
	firstCapacity, total := 0, 0

	for i, capacity := range capacities {
		total += capacity
		if i < first {
			firstCapacity += capacity
		}
	}

	cut := len(members) * firstCapacity / total

	return append(
		splitRegions(points, members[:cut], capacities[:first]),
		splitRegions(points, members[cut:], capacities[first:])...,
	)
}

func sortReadingOrder(points []image.Point, members []int) {
	slices.SortStableFunc(members, func(a, b int) int {
		return compareReadingOrder(points[a], points[b])
	})
}

func compareReadingOrder(a, b image.Point) int {
	return cmp.Or(cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X))
}
