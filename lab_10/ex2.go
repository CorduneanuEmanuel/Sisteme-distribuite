//go:build app1

package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	// "time"

	// "math/rand"
	// "time"
	// "sync"
	"strings"
)


type Message struct{
	Type string
	From int
	Value int
	// Reply int
}


func alege_random(adiacenta []int) int{
	return adiacenta[rand.Intn(len(adiacenta))]
}

func node(id int, val int, adiacenta []int, canale []chan Message){
	x := val

	for{

		<-runda_start
		ok := 0
		if len(adiacenta) > 0{
			q := alege_random(adiacenta)
			canale[q] <- Message{
				Type: "INFECT",
				From: id,
			}
			ok = 1

		}

		runda_done <- ok
	}

}



func main(){
	file, err := os.Open("ex1.txt")
	
	// var lista_adiacenta[][] int

	
	if err != nil{
		fmt.Println(err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var n, m, s int
	if scanner.Scan() {
		// n, _ = strconv.Atoi(scanner.Text())
		linie := strings.Fields(scanner.Text())
		n, _ = strconv.Atoi(linie[0])
		m, _ = strconv.Atoi(linie[1])
		s, _ = strconv.Atoi(linie[2])
	}

	valoare_initiala := make([]int, n)
	if scanner.Scan(){
		// linie := strings.Fields(scanner.Text())
		for i := range n{
			valoare_initiala[i] = i
		}
	}


	canale := make([]chan Message, n+1)
	for i := range canale {
    	canale[i] = make(chan Message, n+1)
	}


	lista_adiacenta := make([][]int, n)
	for i := 0; i < m && scanner.Scan(); i++{
		
		linie := strings.Fields(scanner.Text())
		x, _ := strconv.Atoi(linie[0])
		y, _ := strconv.Atoi(linie[1])
		
		lista_adiacenta[x] = append(lista_adiacenta[x], y)
		lista_adiacenta[y] = append(lista_adiacenta[y], x)
		
	}
	
	infected := make([]bool, n)
	infected[s] = true

	start := make(chan int)
	finish := make(chan int)

	runde := 0
	apeluri := 0
	for i := range n{
		go node(i, i, infected, lista_adiacenta[i], canale, start, finish)

	}

	for{
		runde++

		for range n{
			start <- 0
		}
		
		for range n{
			apeluri += <-finish
		}
		
		for i := 0; i < n; i++ {
			for {
				select {
				case msg := <-canale[i]:
					if msg.Type == "INFECT" {
						infected[i] = true
					}

				default:
					goto urmatorul_nod
				}
			}

		urmatorul_nod:
		}

		gata := true
		for i := range n{
			if !infected[i]{
				gata = false
				break
			}
			
		}

		if gata{
			fmt.Println(runde)
			fmt.Println(apeluri)
			return
		}

	}

	// for i := range n{
		
	// 	go node(i, valoare_initiala[i], false, lista_adiacenta[i], canale)
	// }

}