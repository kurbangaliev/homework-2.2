package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func calcVowels(word string) int {
	cnt := 0
	vowels := "аеёиоуыэюяАЕЁИОУЫЭЮЯ"
	for _, char := range word {
		if strings.ContainsRune(vowels, char) {
			cnt++
		}
	}
	return cnt
}

func main() {
	fmt.Println("Please input string:")

	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		text := scanner.Text()
		fmt.Printf("You entered text:%s\n", text)
		fmt.Printf("Count of entered string: %d\n", len(text))
		fmt.Printf("Count vowels: %d", calcVowels(text))
	}
}
