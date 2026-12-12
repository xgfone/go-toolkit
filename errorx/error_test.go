// Copyright 2026 xgfone
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package errorx

import (
	"errors"
	"fmt"
	"testing"
)

func TestIsType(t *testing.T) {
	raw := errors.New("raw")
	err := NewSensitiveError(raw, "safe")
	for _, tt := range []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "different type", err: raw, want: false},
		{name: "direct", err: err, want: true},
		{name: "typed nil", err: (*SensitiveError)(nil), want: true},
		{name: "wrapped", err: fmt.Errorf("wrapped: %w", err), want: true},
		{name: "joined", err: errors.Join(raw, err), want: true},
		{name: "custom As", err: asSensitiveError{raw}, want: true},
	} {
		if got := IsType[*SensitiveError](tt.err); got != tt.want {
			t.Errorf("%s: IsType[*SensitiveError] = %t, want %t", tt.name, got, tt.want)
		}
	}

	if !IsType[StringsError](Strings([]string{"foo"})) {
		t.Error("IsType[StringsError] = false, want true")
	}
}

type asSensitiveError struct{ error }

func (e asSensitiveError) As(target any) bool {
	p, ok := target.(**SensitiveError)
	if ok {
		*p = NewSensitiveError(e.error, "safe")
	}
	return ok
}
