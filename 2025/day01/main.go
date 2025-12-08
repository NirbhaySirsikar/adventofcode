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

func positiveMod(a, b int) int {
	return (a%b + b) % b
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func part1Ans(lines []string) int {
	ans := 0
	counter := 50

	for i := range lines {
		dir := lines[i][:1]
		rot, _ := strconv.Atoi(lines[i][1:])

		if dir == "L" {
			counter = positiveMod(counter-rot, 100)
		} else {
			counter = positiveMod(counter+rot, 100)
		}
		if counter == 0 {
			ans += 1
		}
	}
	return ans
}

func part2Ans(lines []string) int {
	ans := 0
	counter := 50

	for i := range lines {
		dir := lines[i][:1]
		rot, _ := strconv.Atoi(lines[i][1:])
		fmt.Printf("%d\t%s %d\t->\t", counter, dir, rot)

		if dir == "L" {
			newCounter := counter - rot

			if newCounter <= 0 && counter != 0 {
				ans += 1
			}

			fmt.Printf("%d\t", newCounter)
			ans += absInt(newCounter) / 100
			counter = positiveMod(counter-rot, 100)
		} else {
			newCounter := counter + rot
			fmt.Printf("%d\t", newCounter)
			ans += absInt(newCounter) / 100
			counter = positiveMod(counter+rot, 100)
		}
		fmt.Println("ans: ", ans)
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
