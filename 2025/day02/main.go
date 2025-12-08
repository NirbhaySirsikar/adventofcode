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
	input := lines[0]
	ranges := strings.Split(input, ",")
	for _, r := range ranges {
		rng := strings.Split(r, "-")
		start, _ := strconv.Atoi(rng[0])
		end, _ := strconv.Atoi(rng[1])
		for i := start; i <= end; i++ {
			id := strconv.Itoa(i)
			if len(id)%2 != 0 {
				continue
			} else {
				part1 := id[:len(id)/2]
				part2 := id[len(id)/2:]
				if part1 == part2 {
					ans += i
				}
			}
		}
	}
	return ans
}

func isInvalidId(id string) bool {
	found_seq := id[:1]
	found := true
	for i := 1; i < len(id); {
		left := id[:i]
		right := id[i:]
		if len(left)+len(found_seq) <= len(id) {
			if right[:len(found_seq)] == found_seq {
				i += len(found_seq)
				if i == len(id) {
					return true
				}
				found = true
			} else {
				found_seq = id[:i+1]
				found = false
				i++
			}
		} else {
			return false
		}
	}
	if found {
		return true
	} else {
		return false
	}
}

func isInvalidIdBruteforce(id string) bool {
	for i := 1; i < len(id); i++ {
		found_seq := id[:i]
		for j := i; j < len(id); j += i {
			if j+i <= len(id) {
				if id[j:j+i] == found_seq {
					if j+i == len(id) {
						return true
					}
				} else {
					break
				}
			} else {
				return false
			}
		}
	}
	return false
}

func part2Ans(lines []string) int {
	ans := 0
	input := lines[0]
	ranges := strings.Split(input, ",")
	for _, r := range ranges {
		rng := strings.Split(r, "-")
		start, _ := strconv.Atoi(rng[0])
		end, _ := strconv.Atoi(rng[1])
		for i := start; i <= end; i++ {
			id := strconv.Itoa(i)
			isInvalid := isInvalidIdBruteforce(id)
			if isInvalid {
				ans += i
			}
		}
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
