# AGENTS.md

## Changelog

Update CHANGELOG.md when a change alters what callers of this module can
observe. That covers API that is added, removed, or renamed, changed
behaviour or results, bug fixes, and performance work. Notable internal work
can also be logged, saying that it is not externally detectable.

Skip the entry when nothing a caller could depend on has changed, such as the
wording of an error message, comments, or test-only changes. Where a change
refines something already listed under Unreleased, extend that entry rather
than adding a second entry.

## Geometry types

In the `geom` package, treat the unexported fields of a geometry type (e.g.
`MultiLineString.lines`) as private to that type, even though Go lets the whole
package use them. Outside the type's methods and constructors:

- Read its contents through its methods, e.g. `NumLineStrings` and
  `LineStringN`.
- Build values with its constructor, e.g. `NewMultiLineString(lines)`. Don't
  use a struct literal such as `MultiLineString{nilIfEmpty(lines), ctype}`.

The constructors return an XY geometry when they're given an empty slice. Call
`ForceCoordinatesType` on the result if it has to keep another coordinates
type.

Some existing code doesn't follow this. Don't copy it.
