package mathutil

// Add is exported (uppercase) so other packages can call mathutil.Add.
func Add(a, b int) int {
	return a + b
}

// clampPositive is unexported (lowercase) and only visible inside package mathutil.
func clampPositive(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

// TODO 1: Add an exported Multiply(a, b int) int function.
func Multiply(a, b int) int {
	return a * b
}

// TODO 2: Add an exported Counter struct with exported Name string and unexported value int,
// along with exported Increment() and Value() int methods.

type Counter struct {
	Name  string
	value int
}

func Increment(c *Counter) {
	c.value++
}

func Value(c *Counter) int {
	return c.value
}
