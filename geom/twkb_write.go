package geom

import (
	"encoding/binary"
	"fmt"
	"math"
)

// MarshalTWKB accepts a geometry and generates the corresponding TWKB byte slice.
//
// The precision of the X and Y coordinates must be given, between -8 and +7..
// A positive precision retains information to the right of the decimal place.
// A negative precision rounds up to the left of the decimal place.
//
// Options can be supplied to control whether headers can be added, or
// to control the precision of Z or M coordinates. If not set by an option, the
// Z and M precisions default to precXY, except that they default to 0 when
// precXY is negative (because the Z and M precisions must be between 0 and
// +7).
//
// TWKB cannot represent an empty Point inside a MultiPoint, so the empty Point
// members of a MultiPoint are left out of the output (as PostGIS does). An ID
// list given with TWKBIDList must still have one ID for each member of the
// MultiPoint, and the IDs of the empty members are left out with them.
func MarshalTWKB(g Geometry, precXY int, opts ...TWKBWriterOption) ([]byte, error) {
	var s twkbWriterOptionSet
	// Defaults if not set by opt. The Z and M precisions can't be negative.
	s.precZ, s.precM = 0, 0
	if precXY > 0 {
		s.precZ, s.precM = precXY, precXY
	}
	for _, opt := range opts {
		opt(&s)
	}
	// Check the precisions before the ones for missing dimensions are cleared,
	// so a bad option is an error whatever geometry is passed.
	if precXY < -8 || precXY > 7 {
		return []byte{}, fmt.Errorf("TWKB got precXY = %d, expected it to be between -8 and +7", precXY)
	}
	if s.precZ < 0 || s.precZ > 7 {
		return []byte{}, fmt.Errorf("TWKB got precZ = %d, expected it to be between 0 and +7", s.precZ)
	}
	if s.precM < 0 || s.precM > 7 {
		return []byte{}, fmt.Errorf("TWKB got precM = %d, expected it to be between 0 and +7", s.precM)
	}
	ctype := g.CoordinatesType()
	hasZ := ctype.Is3D()
	hasM := ctype.IsMeasured()
	if !hasZ {
		// Set to zero if not needed, to avoid spurious data in a header.
		s.precZ = 0
	}
	if !hasM {
		// Set to zero if not needed, to avoid spurious data in a header.
		s.precM = 0
	}

	w := newtwkbWriter(hasZ, hasM, precXY, s.precZ, s.precM, s.hasSize, s.hasBBox, s.closeRings, s.idList)
	if err := w.writeGeometry(g); err != nil {
		return nil, fmt.Errorf("failed to marshal TWKB: %w", err)
	}
	return w.formTWKB(), nil
}

// TWKBWriterOption allows setting of optional encoding parameters.
type TWKBWriterOption func(*twkbWriterOptionSet)

type twkbWriterOptionSet struct {
	precZ, precM     int
	hasSize, hasBBox bool
	closeRings       bool
	idList           []int64
}

// TWKBPrecisionZ sets the Z precision to between 0 and 7 inclusive.
// MarshalTWKB returns an error for a value outside that range, even when the
// geometry has no Z (the precision is then left out of the output).
func TWKBPrecisionZ(precZ int) TWKBWriterOption {
	return func(s *twkbWriterOptionSet) {
		s.precZ = precZ
	}
}

// TWKBPrecisionM sets the M precision to between 0 and 7 inclusive.
// MarshalTWKB returns an error for a value outside that range, even when the
// geometry has no M (the precision is then left out of the output).
func TWKBPrecisionM(precM int) TWKBWriterOption {
	return func(s *twkbWriterOptionSet) {
		s.precM = precM
	}
}

// TWKBSizeHeader causes the writer to output a byte size header.
func TWKBSizeHeader() TWKBWriterOption {
	return func(s *twkbWriterOptionSet) {
		s.hasSize = true
	}
}

// TWKBBoundingBoxHeader causes the writer to output a bounding box header.
func TWKBBoundingBoxHeader() TWKBWriterOption {
	return func(s *twkbWriterOptionSet) {
		s.hasBBox = true
	}
}

// TWKBIDList specifies an ID list to be output as a header.
func TWKBIDList(ids []int64) TWKBWriterOption {
	return func(s *twkbWriterOptionSet) {
		s.idList = ids
	}
}

// TWKBCloseRings causes the writer to close all polygon rings
// by outputting the first point again as the final point.
// The spec says this shouldn't be done, but some implementations do.
func TWKBCloseRings() TWKBWriterOption {
	return func(s *twkbWriterOptionSet) {
		s.closeRings = true
	}
}

// twkbWriter holds all state information needed for generating TWKB data
// including information such as the last reference point used in coord deltas.
type twkbWriter struct {
	twkbHeaders  []byte
	twkbBBox     []byte
	twkbContents []byte

	kind  twkbGeometryType
	ctype CoordinatesType

	dimensions int
	precXY     int
	hasZ       bool
	hasM       bool
	precZ      int
	precM      int
	scalings   [twkbMaxDimensions]float64

	hasBBox bool
	hasSize bool
	hasIDs  bool
	hasExt  bool
	isEmpty bool

	refpoint [twkbMaxDimensions]int64

	// bbox is the bounding box that writePointArray extends. It points at
	// ownBBox, except in the writers of the members of a collection, where it
	// points at the box of the collection's writer. That way the coordinates
	// of the members (including those of nested collections) reach the box of
	// the outermost collection directly.
	bbox    *twkbBBox
	ownBBox twkbBBox

	idList []int64

	closeRings bool
}

// twkbBBox accumulates the bounding box of the coordinates written, in the
// scaled integer form that they are written in.
type twkbBBox struct {
	valid bool
	min   [twkbMaxDimensions]int64
	max   [twkbMaxDimensions]int64
}

func newtwkbWriter(
	hasZ, hasM bool,
	precXY, precZ, precM int,
	hasSize, hasBBox, closeRings bool,
	idList []int64,
) *twkbWriter {
	w := twkbWriter{
		hasSize:    hasSize,
		hasBBox:    hasBBox,
		closeRings: closeRings,
	}
	w.bbox = &w.ownBBox

	w.precXY = precXY
	w.scalings[0] = math.Pow10(precXY)
	w.scalings[1] = w.scalings[0]
	w.dimensions = 2

	if hasZ {
		w.hasZ = true
		w.precZ = precZ
		w.scalings[w.dimensions] = math.Pow10(precZ)
		w.dimensions++
	}

	if hasM {
		w.hasM = true
		w.precM = precM
		w.scalings[w.dimensions] = math.Pow10(precM)
		w.dimensions++
	}

	switch {
	case hasZ && hasM:
		w.ctype = DimXYZM
	case hasZ:
		w.ctype = DimXYZ
	case hasM:
		w.ctype = DimXYM
	default:
		w.ctype = DimXY
	}

	w.hasExt = hasZ || hasM

	if len(idList) > 0 {
		w.hasIDs = true
		w.idList = idList
	}

	return &w
}

func copytwkbWriter(other *twkbWriter) *twkbWriter {
	w := newtwkbWriter(
		other.hasZ,       // Assume child has same dimensionality as parent.
		other.hasM,       // Assume child has same dimensionality as parent.
		other.precXY,     // Same precision as in parent.
		other.precZ,      // Same precision as in parent.
		other.precM,      // Same precision as in parent.
		other.hasSize,    // If parent is using a size header, child should too.
		false,            // No bbox in sub-geometries.
		other.closeRings, // If parent requires closed rings, child should too.
		nil,              // No ID list in sub-geometries.
	)
	// The child uses the same precision as the parent, so its coordinates are
	// on the same integer scale and can extend the parent's box directly.
	w.bbox = other.bbox
	return w
}

func (w *twkbWriter) formTWKB() []byte {
	data := make([]byte, 0, len(w.twkbHeaders)+len(w.twkbBBox)+len(w.twkbContents))
	data = append(data, w.twkbHeaders...)
	data = append(data, w.twkbBBox...)
	data = append(data, w.twkbContents...)
	return data
}

func (w *twkbWriter) writeGeometry(g Geometry) error {
	if err := w.writeGeometryByType(g); err != nil {
		return err
	}
	if w.isEmpty {
		// An empty geometry carries only the "is empty" flag. There is no
		// data for a size or bbox header to describe, and writing one would
		// leave bytes behind that the header does not account for.
		return nil
	}
	w.writeAdditionalHeaders()
	return nil
}

func (w *twkbWriter) writeGeometryByType(g Geometry) error {
	switch g.Type() {
	case TypePoint:
		return w.writePoint(g.MustAsPoint())
	case TypeLineString:
		return w.writeLineString(g.MustAsLineString())
	case TypePolygon:
		return w.writePolygon(g.MustAsPolygon())
	case TypeMultiPoint:
		return w.writeMultiPoint(g.MustAsMultiPoint())
	case TypeMultiLineString:
		return w.writeMultiLineString(g.MustAsMultiLineString())
	case TypeMultiPolygon:
		return w.writeMultiPolygon(g.MustAsMultiPolygon())
	case TypeGeometryCollection:
		return w.writeGeometryCollection(g.MustAsGeometryCollection())
	default:
		return fmt.Errorf("geometry has unsupported type: %q", g.Type())
	}
}

func (w *twkbWriter) writePoint(pt Point) error {
	w.writeTypeAndPrecision(twkbTypePoint)

	if ctype := pt.CoordinatesType(); ctype != w.ctype {
		return fmt.Errorf("mismatched Point coordinate dimensions got %s expected %s", ctype, w.ctype)
	}

	if pt.IsEmpty() {
		w.writeIsEmptyHeader()
		return nil
	}
	w.writeInitialHeaders(true)

	w.writePointCoords(pt)
	return nil
}

func (w *twkbWriter) writePointCoords(pt Point) {
	switch pt.CoordinatesType() {
	case DimXY:
		w.writeSinglePointArray(pt.coords.XY.X, pt.coords.XY.Y)
	case DimXYZ:
		w.writeSinglePointArray(pt.coords.XY.X, pt.coords.XY.Y, pt.coords.Z)
	case DimXYM:
		w.writeSinglePointArray(pt.coords.XY.X, pt.coords.XY.Y, pt.coords.M)
	case DimXYZM:
		w.writeSinglePointArray(pt.coords.XY.X, pt.coords.XY.Y, pt.coords.Z, pt.coords.M)
	default:
		panic(fmt.Errorf("point has unknown type %s", pt.CoordinatesType()))
	}
}

func (w *twkbWriter) writeLineString(ls LineString) error {
	w.writeTypeAndPrecision(twkbTypeLineString)

	if ctype := ls.CoordinatesType(); ctype != w.ctype {
		return fmt.Errorf("mismatched LineString coordinate dimensions got %s expected %s", ctype, w.ctype)
	}

	if ls.IsEmpty() {
		w.writeIsEmptyHeader()
		return nil
	}
	w.writeInitialHeaders(true)

	w.writeLineStringCoords(ls)
	return nil
}

func (w *twkbWriter) writeLineStringCoords(ls LineString) {
	coords := ls.Coordinates()
	numPoints := coords.Length()
	w.writeUnsignedVarint(uint64(numPoints))
	w.writePointArray(numPoints, coords.floats)
}

func (w *twkbWriter) writeRing(ls LineString) {
	coords := ls.Coordinates()
	numPoints := coords.Length()
	if !w.closeRings && numPoints >= 2 {
		numPoints-- // Omit the final point in the ring.
	}
	w.writeUnsignedVarint(uint64(numPoints))
	w.writePointArray(numPoints, coords.floats)
}

func (w *twkbWriter) writePolygon(poly Polygon) error {
	w.writeTypeAndPrecision(twkbTypePolygon)

	if ctype := poly.CoordinatesType(); ctype != w.ctype {
		return fmt.Errorf("mismatched Polygon coordinate dimensions got %s expected %s", ctype, w.ctype)
	}

	if poly.IsEmpty() {
		w.writeIsEmptyHeader()
		return nil
	}
	w.writeInitialHeaders(true)

	w.writePolygonRings(poly)
	return nil
}

func (w *twkbWriter) writePolygonRings(poly Polygon) {
	w.writeUnsignedVarint(uint64(poly.NumRings()))

	if poly.NumRings() == 0 {
		return
	}

	ls := poly.ExteriorRing()
	w.writeRing(ls)

	numRings := poly.NumInteriorRings()
	for i := 0; i < numRings; i++ {
		ls = poly.InteriorRingN(i)
		w.writeRing(ls)
	}
}

func (w *twkbWriter) writeMultiPoint(mp MultiPoint) error {
	w.writeTypeAndPrecision(twkbTypeMultiPoint)

	if ctype := mp.CoordinatesType(); ctype != w.ctype {
		return fmt.Errorf("mismatched MultiPoint coordinate dimensions got %s expected %s", ctype, w.ctype)
	}

	// A MultiPoint is written as empty when it has no members at all, and also
	// when every member is an empty Point. Its members are written as bare
	// coordinates with no count or header, so TWKB cannot represent an empty
	// Point member. Empty members are left out instead, as PostGIS does.
	if mp.IsEmpty() {
		w.writeIsEmptyHeader()
		return nil
	}
	w.writeInitialHeaders(true)

	numPoints := mp.NumPoints()
	numNonEmpty := 0
	for i := 0; i < numPoints; i++ {
		if !mp.PointN(i).IsEmpty() {
			numNonEmpty++
		}
	}
	w.writeUnsignedVarint(uint64(numNonEmpty))

	// The ID list has one ID per member, including the empty ones, and the
	// IDs of the empty members are left out along with them.
	if w.hasIDs {
		if numPoints != len(w.idList) {
			return fmt.Errorf("unexpected ID list length %d, expected %d", len(w.idList), numPoints)
		}
		for i := 0; i < numPoints; i++ {
			if !mp.PointN(i).IsEmpty() {
				w.writeSignedVarint(w.idList[i])
			}
		}
	}

	for i := 0; i < numPoints; i++ {
		pt := mp.PointN(i)
		if pt.IsEmpty() {
			continue
		}
		w.writePointCoords(pt)
	}
	return nil
}

func (w *twkbWriter) writeMultiLineString(ml MultiLineString) error {
	w.writeTypeAndPrecision(twkbTypeMultiLineString)

	if ctype := ml.CoordinatesType(); ctype != w.ctype {
		return fmt.Errorf("mismatched MultiLineString coordinate dimensions got %s expected %s", ctype, w.ctype)
	}

	// Each member carries its own point count, so a member that is an empty
	// LineString can be written as a count of zero. Only a MultiLineString
	// with no members at all is written as empty.
	if ml.NumLineStrings() == 0 {
		w.writeIsEmptyHeader()
		return nil
	}
	w.writeInitialHeaders(!ml.IsEmpty())

	numLineStrings := ml.NumLineStrings()
	w.writeUnsignedVarint(uint64(numLineStrings))

	if err := w.writeIDList(numLineStrings); err != nil {
		return err
	}

	for i := 0; i < numLineStrings; i++ {
		ls := ml.LineStringN(i)
		w.writeLineStringCoords(ls)
	}
	return nil
}

func (w *twkbWriter) writeMultiPolygon(mp MultiPolygon) error {
	w.writeTypeAndPrecision(twkbTypeMultiPolygon)

	if ctype := mp.CoordinatesType(); ctype != w.ctype {
		return fmt.Errorf("mismatched MultiPolygon coordinate dimensions got %s expected %s", ctype, w.ctype)
	}

	// Each member carries its own ring count, so a member that is an empty
	// Polygon can be written as a count of zero. Only a MultiPolygon with no
	// members at all is written as empty.
	if mp.NumPolygons() == 0 {
		w.writeIsEmptyHeader()
		return nil
	}
	w.writeInitialHeaders(!mp.IsEmpty())

	numPolygons := mp.NumPolygons()
	w.writeUnsignedVarint(uint64(numPolygons))

	if err := w.writeIDList(numPolygons); err != nil {
		return err
	}

	for i := 0; i < numPolygons; i++ {
		poly := mp.PolygonN(i)
		w.writePolygonRings(poly)
	}
	return nil
}

func (w *twkbWriter) writeGeometryCollection(gc GeometryCollection) error {
	w.writeTypeAndPrecision(twkbTypeGeometryCollection)

	if ctype := gc.CoordinatesType(); ctype != w.ctype {
		return fmt.Errorf("mismatched GeometryCollection coordinate dimensions got %s expected %s", ctype, w.ctype)
	}

	// Each member carries its own header, so a member that is an empty
	// geometry can be written with the empty flag. Only a GeometryCollection
	// with no members at all is written as empty.
	if gc.NumGeometries() == 0 {
		w.writeIsEmptyHeader()
		return nil
	}
	w.writeInitialHeaders(!gc.IsEmpty())

	numGeometries := gc.NumGeometries()
	w.writeUnsignedVarint(uint64(numGeometries))

	if err := w.writeIDList(numGeometries); err != nil {
		return err
	}

	for i := 0; i < numGeometries; i++ {
		subWriter := copytwkbWriter(w)
		g := gc.GeometryN(i)
		if err := subWriter.writeGeometry(g); err != nil {
			return err
		}
		subTWKB := subWriter.formTWKB()
		w.twkbContents = append(w.twkbContents, subTWKB...)
	}
	return nil
}

func (w *twkbWriter) writeTypeAndPrecision(kind twkbGeometryType) {
	w.kind = kind
	w.writeHeaderByte(byte(encodeZigZagInt64(int64(w.precXY))<<4) | byte(w.kind))
}

func (w *twkbWriter) writeIsEmptyHeader() {
	w.isEmpty = true
	// Because this is an empty object, we only need to write the "is empty" bit
	// (and the extended precision information when the geometry has Z or M, so
	// that the coordinates type is retained). In particular, we do not write any
	// size, bbox, or ids, even if those were requested.
	metaheader := twkbIsEmpty
	if w.hasExt {
		metaheader |= twkbHasExtPrec
	}
	w.writeMetadataHeader(metaheader)
	if w.hasExt {
		w.writeExtendedPrecision()
	}
}

// writeInitialHeaders writes the metadata header (and extended precision
// header, if needed). The hasCoords argument says whether the geometry being
// written contains any coordinates. A bounding box describes coordinates, so
// it is only written when there are some: a MultiLineString, MultiPolygon or
// GeometryCollection whose members are all empty has an empty envelope, and
// writing a bbox for it would put one at the origin instead.
func (w *twkbWriter) writeInitialHeaders(hasCoords bool) {
	var metaheader twkbMetadataHeader
	if w.hasExt {
		metaheader |= twkbHasExtPrec
	}
	if w.hasSize {
		metaheader |= twkbHasSize
	}
	if w.hasBBox && hasCoords {
		metaheader |= twkbHasBBox
	} else {
		w.hasBBox = false
	}
	if w.hasIDs {
		metaheader |= twkbHasIDs
	}
	w.writeMetadataHeader(metaheader)

	if w.hasExt {
		w.writeExtendedPrecision()
	}
}

func (w *twkbWriter) writeMetadataHeader(metaheader twkbMetadataHeader) {
	if metaheader&twkbIsEmpty != 0 {
		w.isEmpty = true
	}
	w.writeHeaderByte(byte(metaheader))
}

func (w *twkbWriter) writeExtendedPrecision() {
	var ext byte
	if w.hasZ {
		ext |= 0x01
		ext |= byte(w.precZ << 2)
	}
	if w.hasM {
		ext |= 0x02
		ext |= byte(w.precM << 5)
	}
	w.writeHeaderByte(ext)
}

func (w *twkbWriter) writeSinglePointArray(coords ...float64) {
	w.writePointArray(1, coords)
}

// Convert a given number of points from floating point to integer coordinates.
// Utilise and update the running memory of the previous reference point.
// The input coords must contain numPoints * the number of dimensions values.
func (w *twkbWriter) writePointArray(numPoints int, coords []float64) {
	c := 0
	for i := 0; i < numPoints; i++ {
		for d := 0; d < w.dimensions; d++ {
			fval := coords[c]
			ival := int64(math.Round(fval * w.scalings[d]))
			// Compute bounding box.
			switch {
			case !w.bbox.valid:
				w.bbox.min[d] = ival
				w.bbox.max[d] = ival
			case ival < w.bbox.min[d]:
				w.bbox.min[d] = ival
			case ival > w.bbox.max[d]:
				w.bbox.max[d] = ival
			}
			// Perform coord differencing to find the int value.
			ival -= w.refpoint[d]
			w.twkbContents = binary.AppendVarint(w.twkbContents, ival)
			w.refpoint[d] += ival
			c++
		}
		// After at least one point, the bounding box becomes valid.
		if i == 0 {
			w.bbox.valid = true
		}
	}
}

func (w *twkbWriter) writeAdditionalHeaders() {
	// These are written in this order so that the size of the
	// bbox is included in the size computation.
	if w.hasBBox {
		w.writeBBoxHeader()
	}
	if w.hasSize {
		w.writeSizeHeader(len(w.twkbBBox), len(w.twkbContents))
	}
}

func (w *twkbWriter) writeBBoxHeader() {
	// Store bbox min and delta for each dimension.
	w.twkbBBox = make([]byte, 0, 2*w.dimensions*binary.MaxVarintLen64)
	for d := 0; d < w.dimensions; d++ {
		w.twkbBBox = binary.AppendVarint(w.twkbBBox, w.bbox.min[d])
		w.twkbBBox = binary.AppendVarint(w.twkbBBox, w.bbox.max[d]-w.bbox.min[d])
	}
}

func (w *twkbWriter) writeSizeHeader(bboxLength, contentsLength int) {
	// The size header covers all data after the headers, and goes after any
	// other headers.
	w.twkbHeaders = binary.AppendUvarint(w.twkbHeaders, uint64(bboxLength+contentsLength))
}

func (w *twkbWriter) writeIDList(num int) error {
	if !w.hasIDs {
		return nil
	}
	if num != len(w.idList) {
		return fmt.Errorf("unexpected ID list length %d, expected %d", len(w.idList), num)
	}
	for i := 0; i < num; i++ {
		w.writeSignedVarint(w.idList[i])
	}
	return nil
}

func (w *twkbWriter) writeSignedVarint(val int64) {
	w.twkbContents = binary.AppendVarint(w.twkbContents, val)
}

func (w *twkbWriter) writeUnsignedVarint(val uint64) {
	w.twkbContents = binary.AppendUvarint(w.twkbContents, val)
}

func (w *twkbWriter) writeHeaderByte(b byte) {
	w.twkbHeaders = append(w.twkbHeaders, b)
}
