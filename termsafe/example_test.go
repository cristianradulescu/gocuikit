package termsafe_test

import (
	"fmt"

	"github.com/cristianradulescu/gocuikit/termsafe"
)

func ExampleString() {
	// A window title escape and a newline hidden in a process name.
	name := "evil\x1b]0;pwned\x07name\nnext"
	fmt.Println(termsafe.String(name))
	// Output:
	// evil\x1b]0;pwned\x07name\x0anext
}
