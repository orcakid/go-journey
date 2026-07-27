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
	data, err := os.ReadFile("C:/Users/luvnda/Desktop/go_journey/01-logstat/text.txt")
	if err != nil {
		fmt.Println("не удалось открыть файл, ошибка", err)
		return
	}

	count := make(map[string]int)
	text := string(data)
	textSlise := strings.Split(text, " ")
	for _, w := range textSlise {
		count[w] += 1
	}

	var sliceWords []sortWords

	for k, v := range count {
		sliceWords = append(sliceWords, sortWords{Word: k, Count: v})
	}

	sort.Slice(sliceWords, func(i, j int) bool {
		return sliceWords[i].Count > sliceWords[j].Count
	})

	fmt.Println("Top of 10 popular words or letters or symbols in this text:")
	for i := range 11 {
		fmt.Printf("Слово: %s = %d\n", sliceWords[i].Word, sliceWords[i].Count)

	}

}
