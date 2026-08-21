package structs

// --- Task 06: Move -----------------------------------------------------------
// Level: easy | Type: fix
//
// Move should add dx and dy to the point. The implementation below compiles
// and looks right, but after p.Move(1, 2) the test still sees the old
// coordinates.
//
// Find the bug and fix it. Keep the method name and the fields.
//
// Interview note: the value receiver is a copy. Pointer receiver writes the
// caller's Point. Auto-addressing makes p.Move() still look like a value call.
type Point struct {
	X int
	Y int
}

func (p *Point) Move(dx, dy int) {
	p.X += dx
	p.Y += dy
}
