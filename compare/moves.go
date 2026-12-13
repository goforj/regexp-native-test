// Package main measures the assembly entry cost separately from the scan loop.
package main

import (
	"fmt"
	"os"
	"time"
)

// legacy uses MOVD after loading the four lookup tables.
//
//go:noescape
func legacy(s []byte, step int, tables *[4][16]byte) (at int, lanes uint64)

// vector uses VMOVD between the same broadcasts.
//
//go:noescape
func vector(s []byte, step int, tables *[4][16]byte) (at int, lanes uint64)

// early moves MOVD ahead of every vector broadcast.
//
//go:noescape
func early(s []byte, step int, tables *[4][16]byte) (at int, lanes uint64)

// main checks both strides before timing identical groups in all six orders.
func main() {
	funcs := []func([]byte, int, *[4][16]byte) (int, uint64){legacy, vector, early}
	orders := [][3]int{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}, {1, 0, 2}, {0, 2, 1}}
	var tables [4][16]byte
	tables[0][1], tables[1][0], tables[2][0], tables[3][0] = 1, 1, 1, 1
	for _, step := range []int{1, 2} {
		for _, size := range []int{32, 256, 4096} {
			buf := make([]byte, size+2*step)
			for _, pos := range []int{-1, 0, 31, size - 1} {
				clear(buf)
				want, bits := size, uint64(0)
				if pos >= 0 {
					buf[pos] = 1
					want, bits = pos&^31, 1<<(pos%32)
				}
				for k, fn := range funcs {
					if i, m := fn(buf, step, &tables); i != want || m != bits {
						fmt.Fprintln(os.Stderr, step, size, pos, k, i, m, want, bits)
						os.Exit(1)
					}
				}
			}
			for round := range 12 {
				for _, k := range orders[round%len(orders)] {
					fn := funcs[k]
					start := time.Now()
					sum := 0
					var masks uint64
					for n := 1; ; n++ {
						for range 256 {
							i, m := fn(buf, step, &tables)
							sum += i
							masks |= m
						}
						if elapsed := time.Since(start); elapsed >= 12*time.Millisecond {
							if sum != n*256*(size-32) || masks != 1<<31 {
								os.Exit(1)
							}
							fmt.Println(step, size, round, k, elapsed.Nanoseconds(), n*256)
							break
						}
					}
				}
			}
		}
	}
}
