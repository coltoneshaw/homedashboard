// Package score is the scoring kernel of Goals: a goal's definition and its
// dated rows go in, and the facts a screen draws come out. Progress is
// computed on every read and never stored.
//
// It is pure. Score reads no clock, no database, no setting and no registry,
// so the same inputs and the same day give the same facts whenever the call
// is made. Every input is a local date, every amount is a quantity in whole
// thousandths, and every threshold is a comparison of products, so no status
// depends on how a division rounded.
//
// A track follows one of two rules (FamilyOf). A goal that adds up is judged
// by what it holds against what had come due at the end of the last finished
// rhythm; a goal that stands alone is judged window by window. A goal with
// neither has no status. The kernel returns facts and reasons, never words.
package score
