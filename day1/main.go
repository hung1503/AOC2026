package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input := handleInput()
	top3 := top3Numbers(input)
	btm3 := bottom3Numbers(input)
	top3mul := multiply(top3)
	btm3mul := multiply(btm3)
	fmt.Println(top3mul, btm3mul)
}

func handleInput() map[string]int {
	input, err := os.ReadFile("./input.txt")
	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}
	text := string(input)
	content := strings.Split(string(text), "\n")
	number := make(map[string]int)
	for _, key := range content {
		_, ok := number[key]
		if !ok {
			number[key] = 1
		} else {
			number[key]++
		}
	}
	return number
}

func top3Numbers(input map[string]int) []string {
	top3 := []string{}
	for i := 0; i <= 2; i++ {
		max := 0
		currentMax := ""
		for key, value := range input {
			if value > max {
				max = value
				currentMax = key
			}
		}
		top3 = append(top3, currentMax)
		delete(input, currentMax)
	}
	return top3
}

func bottom3Numbers(input map[string]int) []string {
	btm3 := []string{}
	for i := 0; i <= 2; i++ {
		min := input["716"]
		currentMin := "716"
		for key, value := range input {
			if value < min {
				min = value
				currentMin = key
			}
		}
		btm3 = append(btm3, currentMin)
		delete(input, currentMin)
	}
	return btm3
}

func multiply(num []string) int {
	mul := 1
	for _, value := range num {
		currentNum, _ := strconv.Atoi(value)
		mul *= currentNum
	}
	return mul
}
