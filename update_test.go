package fastjson

import (
	"testing"
)

func TestObjectDelSet(t *testing.T) {
	var p Parser
	var o *Object

	o.Del("xx")

	v, err := p.Parse(`{"fo\no": "bar", "x": [1,2,3]}`)
	if err != nil {
		t.Fatalf("unexpected error during parse: %s", err)
	}
	o, err = v.Object()
	if err != nil {
		t.Fatalf("cannot obtain object: %s", err)
	}

	// Delete x
	o.Del("x")
	if o.Len() != 1 {
		t.Fatalf("unexpected number of items left; got %d; want %d", o.Len(), 1)
	}

	// Try deleting non-existing value
	o.Del("xxx")
	if o.Len() != 1 {
		t.Fatalf("unexpected number of items left; got %d; want %d", o.Len(), 1)
	}

	// Set new value
	vNew := MustParse(`{"foo":[1,2,3]}`)
	o.Set("new_key", vNew)

	// Delete item with escaped key
	o.Del("fo\no")
	if o.Len() != 1 {
		t.Fatalf("unexpected number of items left; got %d; want %d", o.Len(), 1)
	}

	str := o.String()
	strExpected := `{"new_key":{"foo":[1,2,3]}}`
	if str != strExpected {
		t.Fatalf("unexpected string representation for o: got %q; want %q", str, strExpected)
	}

	// Set and Del function as no-op on nil value
	o = nil
	o.Del("x")
	o.Set("x", MustParse(`[3]`))
}

func TestValueDelSet(t *testing.T) {
	var p Parser
	v, err := p.Parse(`{"xx": 123, "x": [1,2,3]}`)
	if err != nil {
		t.Fatalf("unexpected error during parse: %s", err)
	}

	// Delete xx
	v.Del("xx")
	n := v.GetObject().Len()
	if n != 1 {
		t.Fatalf("unexpected number of items left; got %d; want %d", n, 1)
	}

	// Try deleting non-existing value in the array
	va := v.Get("x")
	va.Del("foobar")

	// Delete middle element in the array
	va.Del("1")
	a := v.GetArray("x")
	if len(a) != 2 {
		t.Fatalf("unexpected number of items left in the array; got %d; want %d", len(a), 2)
	}

	// Update the first element in the array
	vNew := MustParse(`"foobar"`)
	va.Set("0", vNew)

	// Add third element to the array
	vNew = MustParse(`[3]`)
	va.Set("3", vNew)

	// Add invalid array index to the array
	va.Set("invalid", MustParse(`"nonsense"`))

	str := v.String()
	strExpected := `{"x":["foobar",3,null,[3]]}`
	if str != strExpected {
		t.Fatalf("unexpected string representation for o: got %q; want %q", str, strExpected)
	}

	// Set and Del function as no-op on nil value
	v = nil
	v.Del("x")
	v.Set("x", MustParse(`[]`))
	v.SetArrayItem(1, MustParse(`[]`))
}

func TestObjectDelClearsReferences(t *testing.T) {
	checkTailCleared := func(t *testing.T, o *Object) {
		t.Helper()
		tail := o.kvs[len(o.kvs):cap(o.kvs)]
		for i, item := range tail {
			if item.k != "" || item.v != nil {
				t.Fatalf("stale reference retained in Object.kvs tail[%d]: k=%q, v=%v", i, item.k, item.v)
			}
		}
	}

	t.Run("fast-path", func(t *testing.T) {
		var p Parser
		v, err := p.Parse(`{"a":"val_a","b":"val_b","c":"val_c"}`)
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		o, err := v.Object()
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}

		o.Del("a")
		if got := o.String(); got != `{"b":"val_b","c":"val_c"}` {
			t.Fatalf("unexpected object after deleting first key; got %q", got)
		}
		checkTailCleared(t, o)

		o.Del("c")
		if got := o.String(); got != `{"b":"val_b"}` {
			t.Fatalf("unexpected object after deleting last key; got %q", got)
		}
		checkTailCleared(t, o)

		o.Del("b")
		if got := o.String(); got != `{}` {
			t.Fatalf("unexpected object after deleting remaining key; got %q", got)
		}
		checkTailCleared(t, o)
	})

	t.Run("slow-path", func(t *testing.T) {
		var p Parser
		v, err := p.Parse(`{"k\na":"val_a","k\nb":"val_b"}`)
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		o, err := v.Object()
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}

		o.Del("k\na")
		if got := o.String(); got != `{"k\nb":"val_b"}` {
			t.Fatalf("unexpected object after deleting escaped key; got %q", got)
		}
		checkTailCleared(t, o)

		o.Del("k\nb")
		if got := o.String(); got != `{}` {
			t.Fatalf("unexpected object after deleting remaining escaped key; got %q", got)
		}
		checkTailCleared(t, o)
	})

	t.Run("arena-reset-after-del", func(t *testing.T) {
		var a Arena
		v := a.NewObject()
		v.Set("first", MustParse(`"ext1"`))
		v.Set("second", MustParse(`"ext2"`))
		v.Del("first")

		o := v.GetObject()
		checkTailCleared(t, o)

		a.Reset()
		checkTailCleared(t, &a.c.vs[:cap(a.c.vs)][0].o)
	})
}

func TestValueArrayDelClearsReferences(t *testing.T) {
	checkTailCleared := func(t *testing.T, v *Value) {
		t.Helper()
		tail := v.a[len(v.a):cap(v.a)]
		for i, item := range tail {
			if item != nil {
				t.Fatalf("stale reference retained in Value.a tail[%d]: %v", i, item)
			}
		}
	}

	t.Run("parser", func(t *testing.T) {
		var p Parser
		v, err := p.Parse(`["a","b","c"]`)
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}

		v.Del("0")
		if got := v.String(); got != `["b","c"]` {
			t.Fatalf("unexpected array after deleting first item; got %q", got)
		}
		checkTailCleared(t, v)

		v.Del("1")
		if got := v.String(); got != `["b"]` {
			t.Fatalf("unexpected array after deleting last item; got %q", got)
		}
		checkTailCleared(t, v)

		v.Del("0")
		if got := v.String(); got != `[]` {
			t.Fatalf("unexpected array after deleting remaining item; got %q", got)
		}
		checkTailCleared(t, v)
	})

	t.Run("arena-reset-after-del", func(t *testing.T) {
		var a Arena
		v := a.NewArray()
		v.SetArrayItem(0, MustParse(`"ext1"`))
		v.SetArrayItem(1, MustParse(`"ext2"`))
		v.Del("0")

		checkTailCleared(t, v)

		a.Reset()
		checkTailCleared(t, &a.c.vs[:cap(a.c.vs)][0])
	})
}
