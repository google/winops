// Copyright 2023 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

//go:build windows
// +build windows

package winlog

import (
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestUtf16ToString(t *testing.T) {
	tests := []struct {
		input []uint16
		size  int
		want  string
	}{
		{syscall.StringToUTF16("foo"), 3, syscall.UTF16ToString(syscall.StringToUTF16("foo"))},
		{syscall.StringToUTF16("北京商务中心区"), len(syscall.StringToUTF16("北京商务中心区")), syscall.UTF16ToString(syscall.StringToUTF16("北京商务中心区"))},
		{syscall.StringToUTF16("foo"), 2, "fo"},
		{syscall.StringToUTF16("foo"), 10, "foo"},
		{[]uint16{'f', 0x0, 0x0, 'o', 'o'}, 5, "f\x00\x00oo"},
		{[]uint16{'f', 0x0, 0x0}, 3, "f"},
	}
	for _, test := range tests {
		got := utf16ToString(test.input, test.size)
		if got != test.want {
			t.Errorf("utf16ToString(%q, %d) = %q, want %q", test.input, test.size, got, test.want)
		}
	}
}

func TestEvtTimeoutMillis(t *testing.T) {
	tests := []struct {
		desc    string
		timeout time.Duration
		want    uint32
	}{
		{
			desc:    "negative timeout is non-blocking",
			timeout: -time.Millisecond,
		},
		{
			desc: "zero timeout is non-blocking",
		},
		{
			desc:    "sub-millisecond timeout rounds up",
			timeout: time.Microsecond,
			want:    1,
		},
		{
			desc:    "whole milliseconds are kept",
			timeout: 2 * time.Second,
			want:    2000,
		},
		{
			desc:    "largest finite timeout is kept",
			timeout: time.Duration(windows.INFINITE-1) * time.Millisecond,
			want:    windows.INFINITE - 1,
		},
		{
			desc:    "infinite timeout is clamped",
			timeout: time.Duration(windows.INFINITE) * time.Millisecond,
			want:    windows.INFINITE - 1,
		},
		{
			desc:    "timeout above uint32 range is clamped",
			timeout: time.Duration(1<<40) * time.Millisecond,
			want:    windows.INFINITE - 1,
		},
	}
	for _, tt := range tests {
		if got := evtTimeoutMillis(tt.timeout); got != tt.want {
			t.Errorf("%s: evtTimeoutMillis(%v) = %d, want %d", tt.desc, tt.timeout, got, tt.want)
		}
	}
}
