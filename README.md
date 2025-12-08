# 🎄 Advent of Code – Go Setup & Usage Guide

This document is a quick refresher on how to run Advent of Code solutions in Go.
Use this when returning after a year and need to remember how things work.

---

## 📁 Folder Structure

Recommended folder layout:

```
adventofcode/
  2024/
    day01/
      main.go
      input.txt
      sample.txt (optional)
    day02/
      main.go
      input.txt
  2025/
    ...
template.go (optional)
README.md
```

Each day has its own folder with:

* `main.go` (solution)
* `input.txt` (puzzle input)
* `sample.txt` (optional test input)

---

## ▶️ Running a Solution

### **Run with real input**

(from inside the day folder)

```
go run main.go < input.txt
```

### **Run with sample input**

```
go run main.go < sample.txt
```

### **Run with debug mode enabled**

```
DEBUG=1 go run main.go < input.txt
```

This will activate debug logging via the `dbg()` helper function.

---

## 🧰 The Advent of Code Go Template

Every day's solution starts from a template like this:

```go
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

// ------------ Solve ------------

func solve(lines []string) (any, any) {
	// dbg("input:", lines)

	part1 := 0
	part2 := 0

	return part1, part2
}
```

Copy this into each day's `main.go`.

---

## 🧪 Testing Quickly

If AoC provides example input in the puzzle description, save it as `sample.txt` and test:

```
go run main.go < sample.txt
```

For debugging line-by-line behavior:

```
DEBUG=1 go run main.go < sample.txt
```

---

## 🛠 How to Extend the Template

If a year has many grid or graph problems, consider adding utilities to:

```
util/
  grid.go
  math.go
  pq.go
```

Initialize a Go module (optional):

```
go mod init adventofcode
```

Then import shared utilities in any day:

```go
import "adventofcode/util"
```

This is optional—use it only if you want reusable helpers.
