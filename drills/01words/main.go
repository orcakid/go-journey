package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

type sortWords struct {
	Word  string
	Count int
}

func main() {
	if len(os.Args) == 1 {
		fmt.Println("не передали аргумент")
		return
	}
	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("не удалось открыть файл, ошибка", err)
		return
	}

	count := make(map[string]int)
	text := string(data)
	textSlise := strings.Fields(text)
	for _, w := range textSlise {
		w = strings.Trim(w, ".,!?;:\"()[]{}«»—-")
		w = strings.ToLower(w)
		if w == "" {
			continue
		}
		count[w] += 1
	}

	var sliceWords []sortWords

	for k, v := range count {
		sliceWords = append(sliceWords, sortWords{Word: k, Count: v})
	}

	sort.Slice(sliceWords, func(i, j int) bool {
		return sliceWords[i].Count > sliceWords[j].Count
	})

	fmt.Println("Top of 10 popular wordsin this text:")
	limit := min(10, len(sliceWords))

	for i := range limit {
		fmt.Printf("Слово: %s = %d\n", sliceWords[i].Word, sliceWords[i].Count)
	}

	fmt.Println(os.Args[1])

}
