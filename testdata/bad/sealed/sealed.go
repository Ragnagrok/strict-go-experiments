package sealed

type Shape interface{ isShape() }

type Circle struct{ R int }
type Square struct{ S int }
type Group struct{ N int }

func (Circle) isShape() {}
func (Square) isShape() {}
func (*Group) isShape() {}

type State int

const (
	Draft State = iota
	Placed
	Shipped
)

type Color string

const (
	Red  Color = "red"
	Blue Color = "blue"
)
