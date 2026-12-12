# runejoin

Split a Go string at any byte. Fold the same ordered (byte index, rune)
events as range, even when the string contains malformed UTF-8.

This experiment models one possible lowering of Hybrid T3 and LX13.
It uses a rolling checksum to make event order visible. The fold joins
by concatenation using powers of the polynomial base modulo 2^64.
A checksum can collide. Correctness rests on the interval argument below.

## Why three bytes are enough

Give each worker its core and up to three more bytes on the right.
Assign a rune to the core containing its first byte. Every lead can be
decoded there because the maximum width is four. A failed decode consumes
one byte, exactly like range. A valid encoded U+FFFD consumes three.

Only an initial run of continuation bytes can be owed to a previous
worker. Defer its first three bytes at most. Any fourth byte is definitely
a separate replacement. Record how many bytes the last successful
decode consumed past the right edge.

For adjacent pieces A and B from the same string, consume A's spill
from B's pending prefix. Each claimed byte is necessarily a continuation.
If B is shorter than the spill, pass the unused claim on. B then has
no body or spill of its own. When A is entirely pending, extend its
deferred prefix up to three bytes instead. All remaining pending bytes
of B become replacements at their original offsets between the two bodies.
This reconstructs exactly the summary obtained by scanning the union,
so either parenthesization of three adjacent pieces gives the same result.
At the root there is no predecessor and all pending bytes are replacements.

Example with one byte per worker

    F0 | 9F | 8D | 8E | 80
    (0, U+1F34E), (4, U+FFFD)

The first worker owes a claim on three bytes. The fifth byte survives
even if the last four workers merge first. Change F0 to FF and all five
bytes become separate replacements.

## Run with Go 1.22 or later

    go vet ./...
    go test -v ./...
    go test -bench . -benchmem -benchtime=300ms -count=3

TestCuts checks all 111,151 strings of length zero through four over
18 representative bytes, plus hand examples. For every subinterval and
split it compares the joined summary to a direct scan. TestWorkers compares
four worker budgets to Go range on 2,000 seeded random inputs with a
multibyte suffix.

Median milliseconds for 8 MiB, three local runs, Go 1.27.5 windows/amd64,
Ryzen 5 PRO 2400GE, eight logical processors.

| Repeating input | range | four workers |
| --- | ---: | ---: |
| ASCII | 14.19 | 9.20 |
| mixed widths | 10.26 | 5.90 |
| malformed | 29.66 | 11.80 |

The parallel path used six allocations per operation versus zero for range.
This is a standalone Go prototype. It does not measure compiler integration,
small inputs, or contention. Use a bounded worker budget. Only pure, total
folds with an associative, ordered combine operation qualify.
