// Copyright 2026 NLP Odyssey Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types

// Bytes represents a Python "bytes" object where a []byte cannot be used,
// that is, as a key of a Go map.
//
// Python "bytes" values are normally loaded as []byte. The elements of Set and
// FrozenSet, and the keys of OrderedDict.Map, are Go map keys instead, so there
// they are stored as Bytes. The methods of these types accept both []byte and
// Bytes.
type Bytes string

// mapKey returns the value to use as a Go map key in place of v.
func mapKey(v interface{}) interface{} {
	if b, ok := v.([]byte); ok {
		return Bytes(b)
	}
	return v
}
