package main

import "fmt"

func upper(a, b, x, u, v, flags int64) int64 {
	l := [9]int64{0, a, x, u, v}
	r := [9]int64{0, b}
	for i := 2; i <= 8; i++ {
		var width int64
		for j := 1; j < i; j++ {
			width += l[j] * r[i-j]
		}
		if i >= 5 && i <= 7 && flags&(1<<(i-5)) != 0 {
			l[i] = width
		}
		r[i] = width - l[i]
	}
	var size int64
	for j := 1; j <= 8; j++ {
		size += l[j] * r[9-j]
	}
	return size
}

func main() {
	for q := int64(2); q < 24; q++ {
		var best, basic int64
		var arg [5]int64
		for a := (q + 1) / 2; a < q; a++ {
			b := q - a
			base := a * a * a * a * b * a * a * a * a
			if base > basic {
				basic = base
			}
			for x := int64(0); x <= a*b; x++ {
				y := a*b - x
				z := a*y + b*x
				for u := int64(0); u <= z; u++ {
					w := a*(z-u) + x*y + b*u
					for flags := int64(0); flags < 8; flags++ {
						c := upper(a, b, x, u, 0, flags)
						f := upper(a, b, x, u, 1, flags)
						h := (upper(a, b, x, u, 2, flags) - 2*f + c) / 2
						g := f - c - h
						candidates := [4]int64{0, w, 0, 0}
						if h < 0 && g > 0 {
							t := g / (-2 * h)
							candidates[2] = min(t, w)
							candidates[3] = min(t+1, w)
						}
						for _, v := range candidates {
							value := (h*v+g)*v + c
							if value > best {
								best = value
								arg = [5]int64{a, x, u, v, flags}
							}
						}
					}
				}
			}
		}
		if got := upper(arg[0], q-arg[0], arg[1], arg[2], arg[3], arg[4]); got != best {
			panic("witness mismatch")
		}
		fmt.Println(q, basic, best, arg)
	}
}
