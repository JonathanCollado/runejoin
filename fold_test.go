package runejoin

import (
	"math/rand"
	"strings"
	"testing"
)

func reference(s string) Digest {
	d := empty
	for i, c := range s {
		d = d.push(i, c)
	}
	return d
}

func check(t *testing.T, s string) {
	if scan(s, 0, len(s)).finish() != reference(s) {
		t.Fatalf("range %x", s)
	}
	// Check the induction step for every interval, including subtrees
	// whose rightmost rune uses bytes outside the subtree.
	for i := 0; i < len(s); i++ {
		for j := i + 2; j <= len(s); j++ {
			want := scan(s, i, j)
			for k := i + 1; k < j; k++ {
				l, r := scan(s, i, k), scan(s, k, j)
				if min(l.spill, r.size) > r.pending || join(l, r) != want {
					t.Fatalf("%x [%d:%d:%d] %+v %+v want %+v", s, i, k, j, l, r, want)
				}
			}
		}
	}
}

func TestCuts(t *testing.T) {
	for _, s := range []string{"", "Hello", "a€🍎�", "\xed\xa0\x80", "\xf4\x8f\xbf\xbf", "\xf0\x90\x80\x80\x80", "\xff\xbf\xc0\x80", "\xf0\x9f\x98", "\x80\x80\x80\x80\x80"} {
		check(t, s)
	}
	alphabet := []byte{0, 127, 128, 143, 144, 159, 160, 191, 192, 194, 223, 224, 237, 239, 240, 244, 245, 255}
	var visit func([]byte)
	visit = func(s []byte) {
		check(t, string(s))
		if len(s) < 4 {
			for _, b := range alphabet {
				visit(append(s, b))
			}
		}
	}
	visit(nil)
}

func TestWorkers(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for trial := 0; trial < 2000; trial++ {
		buf := make([]byte, rng.Intn(64))
		rng.Read(buf)
		s := string(buf) + "🍎�"
		if trial < 200 {
			check(t, s[:min(len(s), 16)])
		}
		for _, n := range []int{1, 2, 7, len(s)} {
			if Fold(s, n) != reference(s) {
				t.Fatalf("workers=%d input=%x", n, s)
			}
		}
	}
	if Fold("", 4) != reference("") {
		t.Fatal("empty")
	}
}

var sink Digest

func BenchmarkFold(b *testing.B) {
	for _, row := range []struct{ name, pattern string }{{"ascii", "abc."}, {"mixed", "a€🍎"}, {"broken", "\xf0\x80a\xff"}} {
		s := strings.Repeat(row.pattern, (8<<20)/len(row.pattern))
		for _, n := range []int{0, 4} {
			name := "range"
			if n > 0 {
				name = "four"
			}
			b.Run(row.name+"/"+name, func(b *testing.B) {
				b.SetBytes(int64(len(s)))
				for i := 0; i < b.N; i++ {
					if n == 0 {
						sink = reference(s)
					} else {
						sink = Fold(s, n)
					}
				}
			})
		}
	}
}
