package main

import "fmt"

const target int64 = 200

func eval(expr string) int64 {
	total, num, sign := int64(0), int64(0), int64(1)
	for i := 0; i < len(expr); i++ {
		switch c := expr[i]; {
		case c >= '0' && c <= '9':
			num = num*10 + int64(c-'0')
		case c == '+':
			total += sign * num
			num, sign = 0, 1
		case c == '-':
			total += sign * num
			num, sign = 0, -1
		}
	}
	return total + sign*num
}

func solve(digits string) []string {
	var out []string
	var build func(i int, expr string)
	build = func(i int, expr string) {
		if i == len(digits) {
			if eval(expr) == target {
				out = append(out, expr)
			}
			return
		}
		build(i+1, expr+string(digits[i]))
		build(i+1, expr+"+"+string(digits[i]))
		build(i+1, expr+"-"+string(digits[i]))
	}
	build(1, string(digits[0]))
	return out
}

func main() {
	solutions := solve("9876543210")
	fmt.Printf("Найдено решений: %d\n", len(solutions))
	for _, s := range solutions {
		fmt.Printf("%s = %d\n", s, eval(s))
	}
}
