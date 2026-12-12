package runejoin

import (
	"sync"
	"unicode/utf8"
)

// Digest is an order-sensitive example fold with arithmetic modulo 2^64.
type Digest struct {
	Count       int
	Hash, Power uint64
}

var empty = Digest{Power: 1}

func (d Digest) push(i int, c rune) Digest {
	const base = 1000003
	return Digest{d.Count + 1, d.Hash*base + uint64(i)*0x110000 + uint64(c) + 1, d.Power * base}
}

func (d Digest) then(e Digest) Digest {
	return Digest{d.Count + e.Count, d.Hash*e.Power + e.Hash, d.Power * e.Power}
}

func replacements(start, n int) Digest {
	d := empty
	for i := 0; i < n; i++ {
		d = d.push(start+i, utf8.RuneError)
	}
	return d
}

// A piece defers up to three initial continuation bytes. Spill counts bytes
// consumed by a complete rune whose lead belongs to this piece.
type piece struct {
	start, size, pending, spill int
	body                        Digest
}

func scan(s string, lo, hi int) piece {
	v := s[lo : hi+min(3, len(s)-hi)]
	a := piece{start: lo, size: hi - lo, body: empty}
	for a.pending < min(a.size, 3) && !utf8.RuneStart(v[a.pending]) {
		a.pending++
	}
	i := a.pending
	for i < a.size {
		c, w := utf8.DecodeRuneInString(v[i:])
		a.body = a.body.push(lo+i, c)
		i += w
	}
	a.spill = i - a.size
	return a
}

// join takes adjacent nonempty pieces from the same immutable input.
func join(a, b piece) piece {
	drop := min(a.spill, b.size)
	carry := 0
	if a.pending == a.size {
		carry = min(3-a.pending, b.pending)
	}
	mid := replacements(b.start+drop+carry, b.pending-drop-carry)
	return piece{a.start, a.size + b.size, a.pending + carry, max(a.spill-b.size, b.spill), a.body.then(mid).then(b.body)}
}

func (a piece) finish() Digest { return replacements(a.start, a.pending).then(a.body) }

// Fold splits on arbitrary byte boundaries. The caller sets a worker budget.
func Fold(s string, workers int) Digest {
	if len(s) == 0 {
		return empty
	}
	n := min(max(workers, 1), len(s))
	if n == 1 {
		return scan(s, 0, len(s)).finish()
	}
	parts := make([]piece, n)
	var wg sync.WaitGroup
	q, r := len(s)/n, len(s)%n
	for k := 0; k < n; k++ {
		lo := k*q + min(k, r)
		hi := lo + q
		if k < r {
			hi++
		}
		wg.Add(1)
		go func() { defer wg.Done(); parts[k] = scan(s, lo, hi) }()
	}
	wg.Wait()
	a := parts[0]
	for _, b := range parts[1:] {
		a = join(a, b)
	}
	return a.finish()
}
