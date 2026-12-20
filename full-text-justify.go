package main

import (
	"fmt"
	"strings"
)

func fullJustify(words []string, maxWidth int) []string {
	var result []string
	n := len(words)

	for i := 0; i < n; {
		j := i
		wordsLen := 0

		for j < n && wordsLen+len(words[j])+(j-i) <= maxWidth {
			wordsLen += len(words[j])
			j++
		}

		gaps := j - i - 1
		var line string

		if j == n || gaps == 0 {
			line = strings.Join(words[i:j], " ")
			line += strings.Repeat(" ", maxWidth-len(line))
		} else {
			totalSpaces := maxWidth - wordsLen
			spacePerGap := totalSpaces / gaps
			extraSpaces := totalSpaces % gaps

			for k := i; k < j; k++ {
				line += words[k]

				if k < j-1 {
					spaces := spacePerGap
					if k-i < extraSpaces {
						spaces++
					}
					line += strings.Repeat(" ", spaces)
				}
			}
		}

		result = append(result, line)
		i = j
	}

	return result
}

func main() {
	words := []string{
		"This", "is", "an", "example",
		"of", "text", "justification.",
	}

	maxWidth := 16

	result := fullJustify(words, maxWidth)

	for _, line := range result {
		fmt.Printf("%q\n", line)
	}
}
