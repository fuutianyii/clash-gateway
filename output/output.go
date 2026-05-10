package output

import (
	"fmt"
	"strings"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Cyan   = "\033[36m"
	Bold   = "\033[1m"
)

func OK(label string) {
	fmt.Printf("  %-20s [%sOK%s]\n", label, Green, Reset)
}

func Fail(label string, reason string) {
	fmt.Printf("  %-20s [%sFAIL%s] %s\n", label, Red, Reset, reason)
}

func Warn(label string, msg string) {
	fmt.Printf("  %-20s [%sWARN%s] %s\n", label, Yellow, Reset, msg)
}

func Header(title string) {
	fmt.Printf("\n%s%s%s%s\n", Bold, Cyan, title, Reset)
	fmt.Println(strings.Repeat("─", 40))
}

func Info(format string, args ...interface{}) {
	fmt.Printf("  "+format+"\n", args...)
}

func Error(format string, args ...interface{}) {
	fmt.Printf("%sError:%s "+format+"\n", append([]interface{}{Red, Reset}, args...)...)
}

func Success(format string, args ...interface{}) {
	fmt.Printf("%s"+format+"%s\n", append([]interface{}{Green}, append(args, Reset)...)...)
}

func Table(headers []string, rows [][]string) {
	cols := len(headers)
	widths := make([]int, cols)
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i, cell := range row {
			if i < cols && len(cell) > widths[i] {
				widths[i] = len(cell)
			}
		}
	}
	fmt.Print("  ")
	for i, h := range headers {
		fmt.Printf("%s%-*s%s  ", Bold, widths[i], h, Reset)
	}
	fmt.Println()
	fmt.Print("  ")
	for i, w := range widths {
		fmt.Print(strings.Repeat("─", w))
		if i < cols-1 {
			fmt.Print("  ")
		}
	}
	fmt.Println()
	for _, row := range rows {
		fmt.Print("  ")
		for i, cell := range row {
			if i < cols {
				fmt.Printf("%-*s  ", widths[i], cell)
			}
		}
		fmt.Println()
	}
}

func Section(title string) {
	fmt.Printf("\n%s▸ %s%s\n", Cyan, title, Reset)
}
