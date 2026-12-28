package fastjson_test

import (
	"fmt"

	"github.com/valyala/fastjson"
)

func ExampleArenaPool() {
	instances := []struct {
		name     string
		versions [][]string
	}{
		{"api", [][]string{{"get"}, {"get", "put"}}},
		{"worker", [][]string{{"run"}}},
	}

	var pool fastjson.ArenaPool
	a := pool.Get()
	root := a.NewObject()
	for _, instance := range instances {
		// Set stores a pointer, so each instance needs its own object.
		versions := a.NewObject()
		for i, names := range instance.versions {
			functions := a.NewArray()
			for j, name := range names {
				functions.SetArrayItem(j, a.NewString(name))
			}
			versions.Set(fmt.Sprintf("v%d", i+1), functions)
		}
		root.Set(instance.name, versions)
	}

	// Marshal before Put resets the arena and invalidates its values.
	data := root.MarshalTo(nil)
	pool.Put(a)
	fmt.Printf("%s\n", data)

	// Output:
	// {"api":{"v1":["get"],"v2":["get","put"]},"worker":{"v1":["run"]}}
}
