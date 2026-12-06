package services

import (
	"reflect"
	"testing"
)

func TestShuffleDeterministic(t *testing.T) {
	base := make([]uint, 100)
	for i := range base {
		base[i] = uint(i + 1)
	}
	a := append([]uint{}, base...)
	b := append([]uint{}, base...)
	shuffleIDs(a, 12345)
	shuffleIDs(b, 12345)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("same seed produced different order")
	}
	if reflect.DeepEqual(a, base) {
		t.Fatal("shuffle did not change order")
	}
	seen := map[uint]bool{}
	for _, v := range a {
		if seen[v] {
			t.Fatalf("duplicate %d", v)
		}
		seen[v] = true
	}
	if len(seen) != len(base) {
		t.Fatal("not a permutation")
	}

	c := append([]uint{}, base...)
	shuffleIDs(c, 54321)
	if reflect.DeepEqual(a, c) {
		t.Fatal("different seeds produced identical order")
	}
}

func TestParseSeed(t *testing.T) {
	for _, raw := range []string{"1", "42", "9223372036854775807"} {
		if _, err := parseSeed(raw); err != nil {
			t.Fatalf("parseSeed(%q): %v", raw, err)
		}
	}
	for _, raw := range []string{"", "0", "-1", "abc", "9223372036854775808", "1.5"} {
		if _, err := parseSeed(raw); err == nil {
			t.Fatalf("parseSeed(%q) should fail", raw)
		}
	}
}

func TestNewSeed(t *testing.T) {
	a, err := newSeed()
	if err != nil {
		t.Fatal(err)
	}
	b, err := newSeed()
	if err != nil {
		t.Fatal(err)
	}
	if a == 0 || a > 1<<63-1 || b == 0 || b > 1<<63-1 {
		t.Fatalf("invalid seeds: %d %d", a, b)
	}
	if a == b {
		t.Fatal("two generated seeds identical")
	}
}
