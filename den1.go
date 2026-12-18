//myslienka je taka, ze vstup precitam z txt suboru,
//ukladam pocet vyskytov roznych ids do mapy a udrzujem si
//poradie toho, ako chodili hodnoty (ak by bol rovnaky
//pocet vyskytu viacerych hodnot) do order, cez ktory
//potom prechadzam a ukladam "dvojice" (struct Item) do
//listu, ktory potom sortnem podla poctu vyskytu

package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type Item struct {
	Id    string
	Pocet int
}

func main() {
	file, _ := os.Open("day1input.txt")
	defer file.Close()

	scanner := bufio.NewScanner(file)

	d := make(map[string]int)
	order := []string{}

	for scanner.Scan() {
		line := scanner.Text()

		_, exists := d[line]
		if !exists {
			order = append(order, line)
		}

		d[line]++
	}

	l := []Item{}

	for _, key := range order {
		l = append(l, Item{key, d[key]})
	}

	// Part jedna
	sort.SliceStable(l, func(i, j int) bool {
		return l[i].Pocet > l[j].Pocet
	})

	// Part dva
	// sort.SliceStable(l, func(i, j int) bool {
	// 	return l[i].Count < l[j].Count
	// })

	l = l[:3]
	fmt.Println(l)

	res := 1

	for _, item := range l {
		num, _ := strconv.Atoi(item.Id)
		res *= num
	}

	fmt.Println(res)
}
