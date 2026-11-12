//go:build app1

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"math"
)

type Robot struct{
	x, y float64 
}
const RADIUS = 15
const UPPER_BOUND = 0.001

func lista_noua_adiacenta(roboti []Robot) [][]int{
	n := len(roboti)
	lista_adiacenta := make([][]int, n)
	for i := 0; i < n - 1; i++{
		for j := i + 1; j < n; j++{
			if euclidian_distance(roboti[i], roboti[j]) <= RADIUS{
				lista_adiacenta[i] = append(lista_adiacenta[i], j)
				lista_adiacenta[j] = append(lista_adiacenta[j], i)	
			}
		}
	}
	return lista_adiacenta
}

func euclidian_distance(r1, r2 Robot) float64{
	return math.Sqrt((r1.x - r2.x)*(r1.x - r2.x)+(r1.y - r2.y)*(r1.y - r2.y))
}



func comprima_roboti(roboti []Robot) []Robot {
	var roboti_activi []Robot
	for _, r := range roboti {
		suprapus := false
		for _, activ := range roboti_activi {
			if euclidian_distance(r, activ) <= UPPER_BOUND {
				suprapus = true
				break
			}
		}
		if !suprapus {
			roboti_activi = append(roboti_activi, r)
		}
	}
	return roboti_activi
}


func main(){
	file, err := os.Open("ex1.txt")
	var roboti[] Robot
	var n int
	// var lista_adiacenta[][] int

	
	if err != nil{
		fmt.Println(err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	
	if scanner.Scan() {
		n, _ = strconv.Atoi(scanner.Text())
	}

	roboti = make([]Robot, 0, n)
	// lista_adiacenta = make([][]int, n)
	 
	for i := 0; i < n; i++{
		if scanner.Scan(){
			linie := scanner.Text()
			l := strings.Split(linie, " ")
			x, _ := strconv.ParseFloat(l[0], 64)
			y, _ := strconv.ParseFloat(l[1], 64)
			
			roboti = append(roboti, Robot{x: x, y: y})
			// roboti[i].x = x
			// roboti[i].y = y
			// y:= strconv.FormatFloat(l[1], 64)
		}

	}


	roboti = comprima_roboti(roboti)

	for k := 1; k <= 50 && len(roboti) > 1; k++ {

		lista_adiacenta := lista_noua_adiacenta(roboti)

		roboti_noi := make([]Robot, len(roboti))
		for i, r := range roboti {
			suma_x := r.x
			suma_y := r.y
			vecini := lista_adiacenta[i]

			for _, vecin := range vecini {
				suma_x += roboti[vecin].x
				suma_y += roboti[vecin].y
			}

			nr_puncte := float64(1 + len(vecini))
			roboti_noi[i] = Robot{x: suma_x / nr_puncte, y: suma_y / nr_puncte}
		}

		roboti = comprima_roboti(roboti_noi)

		fmt.Printf("Iterația %d sunt: %d roboti activi:\n", k, len(roboti))
		for i, r := range roboti {
			fmt.Printf("  Robot %d: %.4f %.4f\n", i, r.x, r.y)
		}
	}

	if len(roboti) == 1 {
		fmt.Printf("\nRendezvous: %.4f %.4f", roboti[0].x, roboti[0].y)
	} else {
		fmt.Printf("\nNu avem rendevous. Sunt %d clustere de roboti", len(roboti))
	}









}