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
	for i := range lines {
		line := lines[i]
		for j := range line {
			total_adj := 0
			if line[j] == '@' {
				if i-1 >= 0 && j-1 >= 0 && lines[i-1][j-1] == '@' {
					total_adj++
				}
				if i-1 >= 0 && lines[i-1][j] == '@' {
					total_adj++
				}
				if i-1 >= 0 && j+1 < len(line) && lines[i-1][j+1] == '@' {
					total_adj++
				}
				if j-1 >= 0 && lines[i][j-1] == '@' {
					total_adj++
				}
				if j+1 < len(line) && lines[i][j+1] == '@' {
					total_adj++
				}
				if i+1 < len(lines) && j-1 >= 0 && lines[i+1][j-1] == '@' {
					total_adj++
				}
				if i+1 < len(lines) && lines[i+1][j] == '@' {
					total_adj++
				}
				if i+1 < len(lines) && j+1 < len(line) && lines[i+1][j+1] == '@' {
					total_adj++
				}
				if total_adj < 4 {
					ans++
				} else {
				}
			} else {
			}
		}
	}
	return ans
}

func part2Ans(lines []string) int {
	ans := 0
	curr_ans := 1
	for curr_ans != 0 {
		curr_ans = 0
		for i := range lines {
			line := lines[i]
			for j := range line {
				total_adj := 0
				if line[j] == '@' {
					if i-1 >= 0 && j-1 >= 0 && lines[i-1][j-1] == '@' {
						total_adj++
					}
					if i-1 >= 0 && lines[i-1][j] == '@' {
						total_adj++
					}
					if i-1 >= 0 && j+1 < len(line) && lines[i-1][j+1] == '@' {
						total_adj++
					}
					if j-1 >= 0 && lines[i][j-1] == '@' {
						total_adj++
					}
					if j+1 < len(line) && lines[i][j+1] == '@' {
						total_adj++
					}
					if i+1 < len(lines) && j-1 >= 0 && lines[i+1][j-1] == '@' {
						total_adj++
					}
					if i+1 < len(lines) && lines[i+1][j] == '@' {
						total_adj++
					}
					if i+1 < len(lines) && j+1 < len(line) && lines[i+1][j+1] == '@' {
						total_adj++
					}
					if total_adj < 4 {
						curr_ans++
						r := []rune(lines[i])
						r[j] = '.'
						lines[i] = string(r)
					} else {
					}
				} else {
				}
			}
		}
		ans += curr_ans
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
