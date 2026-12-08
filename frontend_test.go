//
// obs-teleport. OBS Studio plugin.
// Copyright (C) 2021-2026 Florian Zwoch <fzwoch@gmail.com>
//
// This file is part of obs-teleport.
//
// obs-teleport is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 2 of the License, or
// (at your option) any later version.
//
// obs-teleport is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with obs-teleport. If not, see <http://www.gnu.org/licenses/>.
//

package main

import "testing"

func TestNormalizeAudioTrack(t *testing.T) {
	tests := []struct {
		name      string
		input     int64
		wantTrack int64
		wantMixer uint
		wantValid bool
	}{
		{name: "track 1", input: 1, wantTrack: 1, wantMixer: 0, wantValid: true},
		{name: "track 2", input: 2, wantTrack: 2, wantMixer: 1, wantValid: true},
		{name: "track 3", input: 3, wantTrack: 3, wantMixer: 2, wantValid: true},
		{name: "track 4", input: 4, wantTrack: 4, wantMixer: 3, wantValid: true},
		{name: "track 5", input: 5, wantTrack: 5, wantMixer: 4, wantValid: true},
		{name: "track 6", input: 6, wantTrack: 6, wantMixer: 5, wantValid: true},
		{name: "missing or zero", input: 0, wantTrack: 1, wantMixer: 0, wantValid: false},
		{name: "negative", input: -1, wantTrack: 1, wantMixer: 0, wantValid: false},
		{name: "out of range high", input: 7, wantTrack: 1, wantMixer: 0, wantValid: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotTrack, gotMixer, gotValid := normalizeAudioTrack(tc.input)
			if gotTrack != tc.wantTrack || gotMixer != tc.wantMixer || gotValid != tc.wantValid {
				t.Fatalf("normalizeAudioTrack(%d) = (%d, %d, %v), want (%d, %d, %v)",
					tc.input, gotTrack, gotMixer, gotValid, tc.wantTrack, tc.wantMixer, tc.wantValid)
			}
		})
	}
}
