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
	nums := make([][]int, 0)
	operators := make([]string, 0)
	for _, line := range lines {
		if line[0] == '*' || line[0] == '+' {
			operators = strings.Fields(line)
		} else {
			input := splitInts(line)
			nums = append(nums, input)
		}
	}
	for i := range operators {
		if operators[i] == "*" {
			curr_ans := 1
			for j := 0; j < len(nums); j++ {
				curr_ans *= nums[j][i]
			}
			ans += curr_ans
		} else {
			curr_ans := 0
			for j := 0; j < len(nums); j++ {
				curr_ans += nums[j][i]
			}
			ans += curr_ans
		}
	}
	return ans
}

func part2Ans(lines []string) int {
	ans := 0
	stack := make([]int, 0)
	for j := len(lines[0]) - 1; j >= 0; j-- {
		number := 0
		var operator byte
		for i := range lines {
			if lines[i][j] == '*' || lines[i][j] == '+' {
				operator = lines[i][j]
			} else if lines[i][j] != ' ' {
				digit := int(lines[i][j] - '0')
				number = number*10 + digit
			}
		}
		if number == 0 {
			continue
		}
		stack = append(stack, number)
		switch operator {
		case '*':
			curr_ans := 1
			for _, item := range stack {
				// println("mul item:", item)
				curr_ans *= item
			}
			ans += curr_ans
			stack = make([]int, 0)
			operator = ' '
		case '+':
			curr_ans := 0
			for _, item := range stack {
				// println("add item:", item)
				curr_ans += item
			}
			ans += curr_ans
			stack = make([]int, 0)
			operator = ' '
		}
		number = 0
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
