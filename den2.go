//myslienka: kazde pismeno reprezentuje zvysok po deleni 6, v prvej casti si len jednoducho
//urcim vzdialenost od aktualnej pozicie a pri prechadzani stringu vstupu navysujem celkovu
//vzdialenost o rozdiel akt. pozicie od dalsieho pismena
//v druhej casti si spocitam vsetky vyskyty kazdeho pismena a viem, ze vysledny string bude mat
//poradie pismen presne podla listu poradie - vtedy dosiahnem najvacsiu vzdialenost (lebo vzdy
//robot zacina na r - takze najvacsiu vzdialenost od r prejde jedine po r - takze na zaciatku
//miniem vsetky r, nasledne od r prejde najvacsiu vzdialenost po v (5 krokov), lebo je az posledne,
//tiez miniem vsetky v, potom po b atd..)

package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, _ := os.ReadFile("day2input.txt")
	s := strings.TrimSpace(string(data))

	d := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	// Part jedna

	dist := 0

	for _, i := range s {
		akt := dist % 6
		rozdiel := d[i] - akt
		if rozdiel <= 0 {
			dist += 6 + rozdiel
		} else {
			dist += rozdiel
		}
	}

	fmt.Println(dist)

	// Part dva

	// e := make(map[rune]int)

	// for _, i := range s {
	// 	e[i]++
	// }

	// poradie := []rune{'r', 'v', 'b', 'g', 'y', 'o'}

	// dist := 0

	// for _, i := range poradie {
	// 	_, exists := e[i]
	// 	if exists {
	// 		akt := dist % 6
	// 		rozdiel := d[i] - akt

	// 		if rozdiel <= 0 {
	// 			dist += 6 + rozdiel
	// 		} else {
	// 			dist += rozdiel
	// 		}

	// 		dist += 6 * (e[i] - 1)
	// 	}
	// }

	//fmt.Println(e)
	//fmt.Println(dist)
}
