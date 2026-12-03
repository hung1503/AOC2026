package main

import (
	"fmt"
	"os"
	"strings"
)

const pattern = "roygbv"

// roygbv
// rogbv
// rygbv
func main() {
	input, waypointStats := handleInput()
	distance := runProgram(input)
	optimalDistance := optimalWay(waypointStats)
	fmt.Println(distance)
	fmt.Println(waypointStats, optimalDistance)
}

func handleInput() (string, map[string]int) {
	input, err := os.ReadFile("./input.txt")

	if err != nil {
		fmt.Fprint(os.Stderr, err)
	}
	text := string(input)
	waypointStats := make(map[string]int)
	for _, key := range input {
		_, ok := waypointStats[string(key)]
		if !ok {
			waypointStats[string(key)] = 1
		} else {
			waypointStats[string(key)]++
		}
	}
	return text, waypointStats
}

func runProgram(input string) int {
	ogRoad := strings.Repeat(pattern, len(input))
	road := strings.Repeat(pattern, len(input))
	for _, waypoint := range input {
		_, after, _ := strings.Cut(road, string(waypoint))
		road = after
	}
	distance := len(ogRoad) - len(road) - 1
	return distance
}

func optimalWay(waypointStats map[string]int) int {
	distance := 6
	existProgram := ""
	for i := 0; i < len(pattern); i++ {
		_, ok := waypointStats[string(pattern[i])]
		if !ok {
			continue
		} else {
			distance += len(pattern) * (waypointStats[string(pattern[i])] - 1)
			existProgram += string(pattern[i])
		}
	}
	distance += (len(existProgram)-1)*(len(pattern)-1) - (len(pattern) - len(existProgram)) //wrong formula
	return distance
}
