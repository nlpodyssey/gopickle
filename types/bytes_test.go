// Copyright 2026 NLP Odyssey Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types

import "testing"

func TestNewSetFromSliceWithBytes(t *testing.T) {
	s := NewSetFromSlice([]interface{}{[]byte("a"), []byte("a"), "a"})
	if s.Len() != 2 || !s.Has([]byte("a")) || !s.Has(Bytes("a")) || !s.Has("a") {
		t.Errorf("expected {b'a', 'a'}, actual: %#v", *s)
	}
}

func TestOrderedDictReplacesBytesKey(t *testing.T) {
	o := NewOrderedDict()
	o.Set([]byte("a"), 1)
	o.Set([]byte("b"), 2)
	o.Set([]byte("a"), 3)
	if v, ok := o.Get([]byte("a")); o.Len() != 2 || o.List.Len() != 2 || !ok || v != 3 {
		t.Errorf("expected b'a' => 3 and 2 entries, actual: %v, %d entries", v, o.List.Len())
	}
}
