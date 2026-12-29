# go-q4c - queries for collections in go

## Select from a slice

Install with `go get github.com/cbuschka/go-q4c` in a Go module. This example filters people by ID and prints `Jane`. `ToSlice` returns both the selected values and an error.

```go
package main

import (
	"fmt"
	"log"

	"github.com/cbuschka/go-q4c"
)

type Person struct {
	ID   int
	Name string
}

func main() {
	people := []Person{
		{ID: 1, Name: "Jane"},
		{ID: 2, Name: "Tarzan"},
	}

	selected, err := q4c.SelectFrom(people).
		Where(func(p Person) bool { return p.ID == 1 }).
		ToSlice()
	if err != nil {
		log.Fatal(err)
	}
	for _, person := range selected {
		fmt.Println(person.Name)
	}
}
```

## License
Copyright (c) 2025 by the go-q4c maintainers.

[Apache License, Version 2.0](./license.txt)
