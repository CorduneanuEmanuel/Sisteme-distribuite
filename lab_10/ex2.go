//go:build app1

package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"sync"

	// "time"

	// "math/rand"
	// "time"
	// "sync"
	"strings"
)


type Message struct{
	Type string
	From int
	Value float64
	Reply chan Message
	// Reply int
}


func alege_random(adiacenta []int) int{
	return adiacenta[rand.Intn(len(adiacenta))]
}

func node(id int, val []float64, infected []int, adiacenta []int, canale []chan Message, wg *sync.WaitGroup){
	x := val[id]
	
	for{
		msg := <-canale[id]
		switch msg.Type{
		case "PUSH":
			q := alege_random(adiacenta)
			can := make(chan Message, 1	)
			canale[q] <- Message{
				Type: "PULL",
				From: id,
				Value: x,
				Reply: can,

			}

			raspuns := <-can
			x = (x + raspuns.Value) / 2

		case "PULL":
			
			msg.Reply <- Message{
				Type: "ACK",
				From: id,
				Value: x,

			}
			x = (x + msg.Value) / 2
		}
		val[id] = x
		wg.Done()
	}

}



func main(){
	file, err := os.Open("ex2.txt")
	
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

	valoare_initiala := make([]float64, n)
	if scanner.Scan(){
		linie := strings.Fields(scanner.Text())
		for i := range n{
			valoare_initiala[i], _ = strconv.ParseFloat(linie[i], 64)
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
	
	// infected := make([]bool, n)
	// infected[s] = true

	// start := make(chan int)
	// finish := make(chan int)
	var wg sync.WaitGroup
	runde := s
	// apeluri := 0
	for i := range n{
		go node(i, valoare_initiala, nil, lista_adiacenta[i], canale, &wg)
	}

	for range runde{
		wg.Add(2)
		q := rand.Intn(n)
		canale[q] <- Message{
			Type: "PUSH",
		}
		wg.Wait()

		// for _, j := range valoare_initiala{
		// 		fmt.Printf("%.4f ", j)
		// 	}
		// fmt.Println()
	}

	medie := .0
	for _, i := range valoare_initiala{
		medie += i 
	}
	medie /= float64(n)
	
	ok := true
	for _, i := range valoare_initiala{
		if math.Abs(i - medie) > .0001{
			ok = false
		}
	}

	if ok{
		fmt.Printf("Consens: %.4f\n", valoare_initiala[0])

	}else{
		for _, i := range valoare_initiala{
			fmt.Printf("%.4f ", i)
		}
		fmt.Println()
	}
	

	// for i := range n{
		
	// 	go node(i, valoare_initiala[i], false, lista_adiacenta[i], canale)
	// }

}