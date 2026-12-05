package day1

import (
	"llauderesv/advent-of-code-2026/utils"
	"log"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

type Entry struct {
	Id        int
	Frequency int
}

var idsMap = make(map[int]Entry)

func loadInput() {
	content := utils.Inputs("day1.txt")
	arr := strings.Split(string(content), "\n")

	for i := range arr {
		id, err := strconv.Atoi(arr[i])
		if err != nil {
			log.Fatalf("error converting string to int %s", err)
		}
		_, ok := idsMap[id]
		if !ok {
			idsMap[id] = Entry{Id: id, Frequency: 1}
		} else {
			idsMap[id] = Entry{Id: id, Frequency: idsMap[id].Frequency + 1}
		}
	}
}

func PartOne() string {
	loadInput()

	var entries []Entry
	for _, v := range idsMap {
		entries = append(entries, v)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Frequency > entries[j].Frequency
	})

	if len(entries) < 3 {
		// panic("not enough unique IDs")
		log.Fatalf("not enough unique IDs")
	}

	result := big.NewInt(1)
	for _, entry := range entries[:3] {
		result.Mul(result, big.NewInt(int64(entry.Id)))
	}

	return result.String()
}

func PartTwo() string {
	loadInput()

	var entries []Entry
	for _, v := range idsMap {
		entries = append(entries, v)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Frequency < entries[j].Frequency
	})

	if len(entries) < 3 {
		panic("not enough unique IDs")
	}

	result := big.NewInt(1)
	for _, entry := range entries[:3] {
		result.Mul(result, big.NewInt(int64(entry.Id)))
	}

	return result.String()
}
