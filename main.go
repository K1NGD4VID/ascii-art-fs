package main

import (
	"fmt"
	"os"
	"strings"
)

var banners = map[string]string{
	"standard":     "banners/standard.txt",
	"shadow":   "banners/shadow.txt",
	"thinkertoy":  "banners/thinkertoy.txt",
}

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("Usage: go run . <text> [banner]")
		return
	}

	text := ""
	banner := banners["standard"]

	if len(os.Args) == 2 {
		text = os.Args[2]
	} else if len(os.Args) == 3 {
		if title, exists := banners[os.Args[2]]; exists {
			banner = title
		} else {
			fmt.Println("Banner not supported. Defaulting to standard.")
		}
		text = os.Args[1]
	}

	if text == "" {
		return
	}
	if text == "\\n" {
		fmt.Println()
		return
	}

	standardBytes, err := os.ReadFile(banner)
	if err != nil {
		fmt.Println("Error reading banner file:", err)
		return
	}

	standardStr := strings.ReplaceAll(string(standardBytes), "\r\n", "\n")
	arts := strings.Split(standardStr, "\n")
	text = strings.ReplaceAll(text, "\\n", "\n")
	word := strings.Split(text, "\n")
	result := strings.Builder{}

	for _, t := range word {
		if t == "" {
			result.WriteByte('\n')
			continue
		}
		for i := 0; i < 9; i++ {
			for _, index := range t {
				ascii := int(index) - 32
				if int(index) < 32 || int(index) > 126 {
					continue
				}
				start := ascii * 9
				if start+i < len(arts) {
					result.WriteString(arts[start+i])
				}
			}
			result.WriteByte('\n')
		}
	}
	fmt.Print(result.String())
}
