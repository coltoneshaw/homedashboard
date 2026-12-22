// Package types is the goal types as data: an open registry of what the
// new-goal form, the log control and the drawing need to know about a kind of
// goal. Five types are built in (count, habit, measure, checklist,
// countdown); a module may offer more, which the service converts and hands
// to NewRegistry beside them. Built-in and offered types are the same Type and
// look the same to everything that reads one.
//
// A type never changes how a goal is scored. It has no scoring hook, and the
// registry is never handed to the kernel: the service writes what the type
// says into the goal's own columns when the goal is made, and the kernel reads
// those columns.
//
// There is no package-level list and no init. The registry is a value, built
// once by the service from the built-in types and whatever was offered.
package types
