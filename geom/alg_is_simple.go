package geom

import (
	"math"
	"math/big"
	"sort"
)

// A Shamos-Hoey sweep detects whether any two segments intersect. The sweep
// visits vertices in (X,Y) order, as if the X axis were tilted infinitesimally
// towards Y. This gives a vertical segment a start and an end just like any
// other segment, without having to compute either a tilt or a slope.
//
// Sorting the events and updating the AVL tree take O(n log n) time.
// Only segments currently crossing the sweep need tree nodes.
//
// Until the first forbidden intersection, the active segments stay in the
// same vertical order. Two segments that cross must first become neighbours,
// either when one starts or when a segment between them ends. At that point
// we can check their order at the earlier of their two ends, so the sweep
// never has to process intersection events.
func isSimpleLineString(seq Sequence) bool {
	if seq.Length() < 3 {
		return true
	}
	size := sweepSize(seq)
	if size == 0 {
		return true
	}

	events := lineSweepEvents(seq, size)
	sort.Sort(events)
	peak, ok := events.peakActive(seq)
	if !ok {
		return false
	}
	nodes := make([]sweepNode, peak)
	var root, free *sweepNode
	for _, event := range events {
		p := event.point
		neighbours := event.neighbours(seq)

		// End segments before starting new ones at the same vertex.
		// Only the two incident segments can legally meet here.
		for _, q := range neighbours {
			if q.Less(p) {
				var retired *sweepNode
				root, retired = root.remove(line{q, p}, nil, nil)
				if retired == nil {
					return false
				}
				// Reuse removed nodes via a free list in the left child link.
				retired.left = free
				free = retired
			}
		}
		for _, q := range neighbours {
			if p.Less(q) {
				var seg *sweepNode
				if free == nil {
					seg, nodes = &nodes[0], nodes[1:]
				} else {
					seg, free = free, free.left
				}
				*seg = sweepNode{ln: line{p, q}, height: 1}
				var ok bool
				root, ok = root.insert(seg, nil, nil)
				if !ok {
					return false
				}
			}
		}
	}
	return true
}

// Count vertices after collapsing consecutive duplicates. If the points
// are monotone in either (X,Y) or (Y,X) order, the entire path is too.
// It cannot revisit a point, so return zero to skip the sweep.
func sweepSize(seq Sequence) int {
	p, end := seq.GetXY(0), seq.GetXY(seq.Length()-1)
	xForward, yForward := p.Less(end), yFirst(p).Less(yFirst(end))
	monotoneX, monotoneY := true, true
	size := 1
	for i := 1; i < seq.Length(); i++ {
		q := seq.GetXY(i)
		if p == q {
			continue
		}
		monotoneX = monotoneX && p.Less(q) == xForward
		monotoneY = monotoneY && yFirst(p).Less(yFirst(q)) == yForward
		size++
		p = q
	}
	if monotoneX || monotoneY {
		return 0
	}
	return size
}

func yFirst(p XY) XY {
	return XY{p.Y, p.X}
}

// The incident segments are described by indices into the original
// sequence. At an open end, the missing neighbour is the point itself.
type sweepEvent struct {
	point      XY
	prev, next int
}

func (event sweepEvent) neighbours(seq Sequence) [2]XY {
	return [2]XY{seq.GetXY(event.prev), seq.GetXY(event.next)}
}

type sweepEvents []sweepEvent

func (events sweepEvents) Len() int           { return len(events) }
func (events sweepEvents) Less(i, j int) bool { return events[i].point.Less(events[j].point) }
func (events sweepEvents) Swap(i, j int)      { events[i], events[j] = events[j], events[i] }

// Reject repeated vertices and count the most segments active at once.
// This bounds the node pool before the sweep starts. A circle, for
// example, needs just two nodes even if it has thousands of vertices.
func (events sweepEvents) peakActive(seq Sequence) (int, bool) {
	active, peak := 0, 0
	for i, e := range events {
		if i > 0 && e.point == events[i-1].point {
			return 0, false
		}
		for _, q := range e.neighbours(seq) {
			if e.point.Less(q) {
				active++
			} else if q.Less(e.point) {
				active--
			}
		}
		peak = maxInt(peak, active)
	}
	return peak, true
}

// Collapse consecutive equal points and merge the ends of a closed line.
// Any other repetition is a forbidden self-touch.
func lineSweepEvents(seq Sequence, size int) sweepEvents {
	events := make(sweepEvents, 1, size)
	first := seq.GetXY(0)
	events[0] = sweepEvent{point: first}
	for i := 1; i < seq.Length(); i++ {
		ln, ok := getLine(seq, i)
		if !ok {
			continue
		}
		events[len(events)-1].next = i
		events = append(events, sweepEvent{ln.b, i - 1, i})
	}
	last := len(events) - 1
	if last > 0 && events[last].point == events[0].point {
		events[0].prev = events[last].prev
		events = events[:last]
	}
	return events
}

// The active segments form an AVL tree, ordered from bottom to top. Each
// segment runs from its lexicographically smaller endpoint to its larger one.
type sweepNode struct {
	ln          line
	left, right *sweepNode
	height      int
}

// Compare at the starting point. For two segments starting at the same
// vertex, compare their directions instead. A tie means either an endpoint
// on the interior of a segment or an overlap, both of which are forbidden.
func (n *sweepNode) insert(seg, below, above *sweepNode) (*sweepNode, bool) {
	if n == nil {
		return seg, below.staysBelow(seg) && seg.staysBelow(above)
	}
	p := seg.ln.a
	if p == n.ln.a {
		p = seg.ln.b
	}
	var ok bool
	switch sweepSide(n.ln, p) {
	case -1:
		n.left, ok = n.left.insert(seg, below, n)
	case 1:
		n.right, ok = n.right.insert(seg, n, above)
	default:
		return nil, false
	}
	return n.balance(), ok
}

// remove returns the updated root and the node available for reuse.
// A nil removed node indicates that the path is not simple.
func (n *sweepNode) remove(ln line, below, above *sweepNode) (*sweepNode, *sweepNode) {
	if n == nil {
		return nil, nil
	}
	if n.ln == ln {
		// The immediate neighbours become adjacent when this segment ends.
		if n.left != nil {
			below = n.left
			for below.right != nil {
				below = below.right
			}
		}
		if n.right != nil {
			above = n.right
			for above.left != nil {
				above = above.left
			}
		}
		if !below.staysBelow(above) {
			return nil, nil
		}
		if n.left == nil {
			return n.right, n
		}
		if n.right == nil {
			return n.left, n
		}
		above.left, above.right = n.left, n.right.removeMin()
		return above.balance(), n
	}

	// Compare at the ending point. Segments ending together are ordered
	// by their directions just before the common endpoint.
	p := ln.b
	if p == n.ln.b {
		p = ln.a
	}
	var retired *sweepNode
	switch sweepSide(n.ln, p) {
	case -1:
		n.left, retired = n.left.remove(ln, below, n)
	case 1:
		n.right, retired = n.right.remove(ln, n, above)
	default:
		return nil, nil
	}
	return n.balance(), retired
}

// Two neighbours must remain strictly ordered until the earlier end. A
// common end is allowed: the sweep will reject a repeated vertex separately.
func (n *sweepNode) staysBelow(above *sweepNode) bool {
	if n == nil || above == nil || n.ln.b == above.ln.b {
		return true
	}
	if n.ln.b.Less(above.ln.b) {
		return sweepSide(above.ln, n.ln.b) < 0
	}
	return sweepSide(n.ln, above.ln.b) > 0
}

func (n *sweepNode) removeMin() *sweepNode {
	if n.left == nil {
		return n.right
	}
	n.left = n.left.removeMin()
	return n.balance()
}

func (n *sweepNode) treeHeight() int {
	if n == nil {
		return 0
	}
	return n.height
}

func (n *sweepNode) updateHeight() {
	n.height = 1 + maxInt(n.left.treeHeight(), n.right.treeHeight())
}

func (n *sweepNode) balance() *sweepNode {
	n.updateHeight()
	switch {
	case n.left.treeHeight() > n.right.treeHeight()+1:
		if n.left.right.treeHeight() > n.left.left.treeHeight() {
			n.left = n.left.rotateLeft()
		}
		return n.rotateRight()
	case n.right.treeHeight() > n.left.treeHeight()+1:
		if n.right.left.treeHeight() > n.right.right.treeHeight() {
			n.right = n.right.rotateRight()
		}
		return n.rotateLeft()
	default:
		return n
	}
}

func (n *sweepNode) rotateLeft() *sweepNode {
	r := n.right
	n.right, r.left = r.left, n
	n.updateHeight()
	r.updateHeight()
	return r
}

func (n *sweepNode) rotateRight() *sweepNode {
	l := n.left
	n.left, l.right = l.right, n
	n.updateHeight()
	l.updateHeight()
	return l
}

// sweepSide returns the sign of the orientation of a point relative to an
// ordered segment. A wrong sign can corrupt the order of the entire tree,
// so use exact arithmetic when cancellation, overflow or underflow could
// change the sign.
func sweepSide(ln line, p XY) int {
	a, b := ln.a, ln.b
	switch {
	case a.X == b.X:
		return sweepCompare(a.X, p.X)
	case a.Y == b.Y || p.X == a.X:
		return sweepCompare(p.Y, a.Y)
	case p.X == b.X:
		return sweepCompare(p.Y, b.Y)
	}

	// The test point often lies close to one of the endpoints. Use it
	// as the origin to avoid subtracting two large, almost equal products.
	lhs := float64((a.X - p.X) * (b.Y - p.Y))
	rhs := float64((a.Y - p.Y) * (b.X - p.X))
	det := lhs - rhs
	// The relative error bound covers the two subtractions and product
	// on each side, followed by the final subtraction. The absolute term
	// covers rounding in the subnormal range.
	bound := 1e-15*(math.Abs(lhs)+math.Abs(rhs)) + 8*math.SmallestNonzeroFloat64
	if det > bound {
		return 1
	}
	if det < -bound {
		return -1
	}

	if a.validate() != nil || b.validate() != nil || p.validate() != nil {
		return 0
	}
	// The difference of finite floats is a multiple of 2^-1074 with
	// magnitude below 2^1025. Its exact significand needs at most 2099
	// bits, so 4200 bits also cover either product without rounding.
	const precision = 4200
	var ax, ay, bx, by, tmp big.Float
	ax.SetPrec(precision).SetFloat64(a.X)
	ay.SetPrec(precision).SetFloat64(a.Y)
	bx.SetPrec(precision).SetFloat64(b.X)
	by.SetPrec(precision).SetFloat64(b.Y)
	ax.Sub(&ax, tmp.SetFloat64(p.X))
	bx.Sub(&bx, &tmp)
	ay.Sub(&ay, tmp.SetFloat64(p.Y))
	by.Sub(&by, &tmp)
	return ax.Mul(&ax, &by).Cmp(ay.Mul(&ay, &bx))
}

func sweepCompare(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}
