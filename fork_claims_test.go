//
// Copyright (c) 2015-2026 MinIO, Inc.
//
// This file is part of MinIO Object Storage stack
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.
//

package madmin

import (
	"bytes"
	"encoding/binary"
	"runtime"
	"testing"

	"github.com/tinylib/msgp/msgp"
)

// The generated decoders allocate as the data arrives, not by the count a
// header claims (fork/notes/01-bounded-allocations.md). ErrCounts comes to
// aursu/minio from its peers in the replication statistics.
func TestForkClaims(t *testing.T) {
	const claim, budget = 1 << 20, 4 << 20
	one, err := (&TimedErrStats{ErrCounts: map[string]int{"a": 1}}).MarshalMsg(nil)
	if err != nil {
		t.Fatal(err)
	}
	two, err := (&TimedErrStats{ErrCounts: map[string]int{"a": 1, "b": 2}}).MarshalMsg(nil)
	if err != nil {
		t.Fatal(err)
	}
	at := 0
	for at < len(one) && at < len(two) && one[at] == two[at] {
		at++
	}
	if at == len(one) || at == len(two) {
		t.Fatal("the two encodings do not differ")
	}
	msg := binary.BigEndian.AppendUint32(append(bytes.Clone(one[:at]), 0xdf), claim) // map32
	allocated := func(f func()) uint64 {
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		f()
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}
	if n := allocated(func() { err = new(TimedErrStats).DecodeMsg(msgp.NewReader(bytes.NewReader(msg))) }); err == nil || n > budget {
		t.Errorf("DecodeMsg: error %v, allocated %d bytes for a message of %d", err, n, len(msg))
	}
	if n := allocated(func() { _, err = new(TimedErrStats).UnmarshalMsg(msg) }); err == nil || n > budget {
		t.Errorf("UnmarshalMsg: error %v, allocated %d bytes for a message of %d", err, n, len(msg))
	}
}
