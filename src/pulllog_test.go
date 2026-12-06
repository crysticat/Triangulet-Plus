package main

import "testing"

func TestNotablePullLogCriteria(t *testing.T) {
	cases := []struct {
		name string
		rarity string
		isNew bool
		want bool
	}{
		{"common", "Common", false, false},
		{"new common", "Common", true, false},
		{"uncommon", "Uncommon", false, false},
		{"new uncommon", "Uncommon", true, false},
		{"rare", "Rare", false, false},
		{"new rare", "Rare", true, true},
		{"epic", "Epic", false, false},
		{"legendary", "Legendary", false, false},
		{"chroma", "Chroma", false, true},
		{"mystical", "Mystical", false, true},
		{"unique", "Unique", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := notable(openResp{Rarity: tc.rarity, New: tc.isNew}); got != tc.want {
				t.Fatalf("notable(%q, new=%v) = %v, want %v", tc.rarity, tc.isNew, got, tc.want)
			}
		})
	}
}
