package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var debug = os.Getenv("DEBUG") == "1"

func dbg(args ...any) {
	if debug {
		fmt.Println(args...)
	}
}

func main() {
	lines := readLines()
	answer1, answer2 := solve(lines)
	fmt.Println("Part 1:", answer1)
	fmt.Println("Part 2:", answer2)
}

// ------------ Input Helpers ------------

func readLines() []string {
	scanner := bufio.NewScanner(os.Stdin)
	const maxCapacity = 10 * 1024 * 1024
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	lines := []string{}
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func readInts(lines []string) []int {
	arr := make([]int, len(lines))
	for i, s := range lines {
		n, _ := strconv.Atoi(strings.TrimSpace(s))
		arr[i] = n
	}
	return arr
}

func splitInts(s string) []int {
	parts := strings.Fields(s)
	arr := make([]int, len(parts))
	for i, p := range parts {
		n, _ := strconv.Atoi(p)
		arr[i] = n
	}
	return arr
}

func part1Ans(lines []string) int {
	ans := 0
	for _, bank := range lines {
		best := 0
		for i := 0; i < len(bank); i++ {
			for j := i + 1; j < len(bank); j++ {
				v := 10*int(bank[i]-'0') + int(bank[j]-'0')
				if v > best {
					best = v
				}
			}
		}
		ans += best
	}
	return ans
}

func part2Ans(lines []string) any {
	ans := 0
	k := 12

	maxSubseq := func(s string) string {
		stack := make([]byte, 0, k)
		for i := range s {
			for len(stack) > 0 && s[i] > stack[len(stack)-1] && len(stack)+len(s)-i > k {
				stack = stack[:len(stack)-1]
			}
			if len(stack) < k {
				stack = append(stack, s[i])
			}
		}
		return string(stack)
	}

	for i := range lines {
		bank := lines[i]
		maxSeq := maxSubseq(bank)
		maxSeqInt, _ := strconv.Atoi(maxSeq)
		ans += maxSeqInt
	}
	return ans
}

// ------------ Solve ------------

func solve(lines []string) (any, any) {
	// dbg("input:", lines)

	part1 := part1Ans(lines)
	part2 := part2Ans(lines)

	return part1, part2
}
