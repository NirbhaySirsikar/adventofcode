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
	// test: 10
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
	rays := make([]bool, len(lines[0]))
	for i, letter := range lines[0] {
		if letter == 'S' {
			rays[i] = true
		} else {
			rays[i] = false
		}
	}

	curr_rays := rays
	for _, line := range lines {
		for j, letter := range line {
			if letter == '^' && rays[j] {
				ans++
				curr_rays[j] = false
				if j+1 < len(line) {
					curr_rays[j+1] = true
				}
				if j-1 >= 0 {
					curr_rays[j-1] = true
				}
			}
		}
		rays = curr_rays
	}

	return ans
}

func part2Ans(lines []string) int {
	ans := 1
	rays := make([]int, len(lines[0]))
	for i, letter := range lines[0] {
		if letter == 'S' {
			rays[i] = 1
		} else {
			rays[i] = 0
		}
	}

	curr_rays := rays
	for _, line := range lines {
		for j, letter := range line {
			if letter == '^' && rays[j] != 0 {
				curr_rays[j-1] += curr_rays[j]
				curr_rays[j+1] += curr_rays[j]
				ans += curr_rays[j]
				curr_rays[j] = 0
			}
		}
		rays = curr_rays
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
