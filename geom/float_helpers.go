package geom

import "strconv"

// appendFloat appends the decimal representation of f to dst and returns it.
func appendFloat(dst []byte, f float64) []byte {
	return strconv.AppendFloat(dst, f, 'f', -1, 64)
}
