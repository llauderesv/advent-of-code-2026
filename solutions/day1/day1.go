package day1

import (
	"fmt"
	"llauderesv/advent-of-code-2026/utils"
	"log"
	"strconv"
	"strings"
)

type Entry struct {
	Id        int
	Frequency int
}

func getEntries() []Entry {
	var idsMap = make(map[int]Entry)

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

	var entries []Entry
	for _, v := range idsMap {
		entries = append(entries, v)
	}

	return entries
}

func PartOne() string {
	entries := getEntries()

	var first, second, third Entry
	for _, e := range entries {
		if e.Frequency > first.Frequency {
			third = second
			second = first
			first = e
		} else if e.Frequency > second.Frequency {
			third = second
			second = e
		} else if e.Frequency > third.Frequency {
			third = e
		}
	}

	fmt.Printf("First: %d, Second: %d, Third: %d", first, second, third)

	// sort.Slice(entries, func(i, j int) bool {
	// 	return entries[i].Frequency > entries[j].Frequency
	// })

	// if len(entries) < 3 {
	// 	panic("not enough unique IDs")
	// }

	result := first.Id * second.Id * third.Id
	// for _, entry := range entries[:3] {
	// 	result.Mul(result, big.NewInt(int64(entry.Id)))
	// }

	return strconv.Itoa(result)
}

func PartTwo() string {

	entries := getEntries()

	var first, second, third Entry
	for _, e := range entries {
		if first.Frequency == 0 || e.Frequency < first.Frequency {
			third = second
			second = first
			first = e
		} else if second.Frequency == 0 || e.Frequency < second.Frequency {
			third = second
			second = e
		} else if third.Frequency == 0 || e.Frequency < third.Frequency {
			third = e
		}
	}

	fmt.Printf("First: %d, Second: %d, Third: %d", first, second, third)

	// sort.Slice(entries, func(i, j int) bool {
	// 	return entries[i].Frequency < entries[j].Frequency
	// })

	// if len(entries) < 3 {
	// 	panic("not enough unique IDs")
	// }

	// result := big.NewInt(1)
	// for _, entry := range entries[:3] {
	// 	result.Mul(result, big.NewInt(int64(entry.Id)))
	// }

	result := first.Id * second.Id * third.Id

	return strconv.Itoa(result)
}
