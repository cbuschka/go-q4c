package q4c_test

import (
	"fmt"

	"github.com/cbuschka/go-q4c"
)

func ExampleSelectFrom() {
	people := []string{"Jane", "Tarzan", "Joe"}
	selected, err := q4c.SelectFrom(people).
		Where(func(name string) bool { return len(name) <= 4 }).
		ToSlice()
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, name := range selected {
		fmt.Println(name)
	}
	// Output:
	// Jane
	// Joe
}
