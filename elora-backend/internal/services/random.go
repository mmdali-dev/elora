package services

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"strconv"
)

var errInvalidSeed = errors.New("invalid seed")

// shuffleIDs deterministically permutes ids in place using splitmix64.
func shuffleIDs(ids []uint, seed uint64) {
	state := seed
	for i := len(ids) - 1; i > 0; i-- {
		state += 0x9e3779b97f4a7c15
		z := state
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z ^= z >> 31
		j := int(z % uint64(i+1))
		ids[i], ids[j] = ids[j], ids[i]
	}
}

func parseSeed(raw string) (uint64, error) {
	if raw == "" {
		return 0, errInvalidSeed
	}
	v, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || v == 0 || v > 1<<63-1 {
		return 0, errInvalidSeed
	}
	return v, nil
}

func newSeed() (uint64, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0, err
	}
	v := binary.BigEndian.Uint64(b[:]) & (1<<63 - 1)
	if v == 0 {
		v = 1
	}
	return v, nil
}
