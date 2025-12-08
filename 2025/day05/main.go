package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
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

type Range struct {
	Start int
	End   int
}

func part1Ans(lines []string) int {
	ans := 0
	ranges := []Range{}

	firstInputDone := false

	for i := range lines {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			firstInputDone = true
			continue
		}

		if !firstInputDone {
			parts := strings.Split(line, "-")
			start, _ := strconv.Atoi(parts[0])
			end, _ := strconv.Atoi(parts[1])

			ranges = append(ranges, Range{start, end})

		} else {
			id, _ := strconv.Atoi(line)
			for _, r := range ranges {
				if id >= r.Start && id <= r.End {
					println("id", id, "in range ", r.Start, " and ", r.End)
					ans++
					break
				}
			}
		}
	}

	return ans
}

func part2Ans(lines []string) int {
	ans := 0

	ranges := []Range{}
	compressed_ranges := []Range{}

	for i := range lines {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			break
		}
		parts := strings.Split(line, "-")
		start, _ := strconv.Atoi(parts[0])
		end, _ := strconv.Atoi(parts[1])
		ranges = append(ranges, Range{start, end})
	}

	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].Start == ranges[j].Start {
			return ranges[i].End < ranges[j].End
		} else {
			return ranges[i].Start < ranges[j].Start
		}
	})

	current_range := ranges[0]
	for i := 1; i < len(ranges); i++ {
		r := ranges[i]
		if current_range.End >= r.Start {
			current_range = Range{current_range.Start, max(current_range.End, r.End)}
		} else {
			compressed_ranges = append(compressed_ranges, Range{current_range.Start, current_range.End})
			current_range = r
		}
	}

	compressed_ranges = append(compressed_ranges, Range{current_range.Start, current_range.End})

	for _, r := range compressed_ranges {
		println("compressed range:", r.Start, "-", r.End)
		ans += 1 + r.End - r.Start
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
