//go:build app1

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"math/rand"
	// "time"
	"sync"
)

// Message reprezinta un mesaj transmis intre noduri in Runda 1 sau 2
type Message struct {
	SenderID int
	Round int // 1 pentru starea curenta , 2 pentru valoarea Tie
	Value int // 0 sau 1
}
type Node struct {
	id int
	x int // starea curenta x_i(t)
	s int
	n int // numarul de noduri din sistem
	isByzantine bool // comportamentul la iteratia curenta
	inbox chan Message
	U []int
	maj int
	mult int
	tie int
}


// func (node Node) alfa_majoritate(nod []Node) bool{
// 	count_0 := 0
// 	for _, n := range nod{

// 	}

// }

func broadcast(noduri []*Node, sender *Node, value int, round int) {
    for _, node := range noduri {

        
        msg := Message{
            SenderID: sender.id,
            Round:    round,
            Value:    value,
        }

        node.inbox <- msg
    }
}


func primeste_mesaj(node *Node, n int) {
    for i := 0; i < n; i++ {
        msg := <-node.inbox

		node.U = append(node.U, msg.Value)
        
    }
}

func alege_rand(nod []Node) *Node{
	nod_nou := make([]int, 0, len(nod))
	for n, _ := range nod{
		if !nod[n].isByzantine{
			nod_nou = append(nod_nou, n)
		}
	}
	return &nod[nod_nou[rand.Intn(len(nod_nou))]]
}


func majority(U []int) (int, int) {
    count0 := 0
    count1 := 0

    for _, v := range U {
        if v == 0 {
            count0++
        } else {
            count1++
        }
    }

    if count0 >= count1 {
        return 0, count0
    }

    return 1, count1
}

// func alfa_majoritate(nod []Node) bool{
// 	count_0 := 0
// 	for _, n := range nod{

// 	}
// }


func main(){
	file, err := os.Open("ex1.txt")
	if err != nil{
		fmt.Println("Eroare la deschiderea fisierului")
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)

	var n, s int
	if scanner.Scan(){
		n, _ = strconv.Atoi(scanner.Text())
	}
	if scanner.Scan(){
		s, _ = strconv.Atoi(scanner.Text())
	}


	binar := make([]int, n)
	for i, _ := range binar{
		if scanner.Scan(){
			binar[i], _ = strconv.Atoi(scanner.Text()) 

		}
	}

	noduri := make([]*Node, n)

	perm := rand.Perm(n)
	bizantine := make(map[int]bool)
	for i := 0; i < s; i++ {
	    bizantine[perm[i]] = true
	}

	for i := range len(noduri){
		noduri[i] = &Node{
			id: i,
			x: binar[i],
			s: s,
			n: n, 
			isByzantine: bizantine[i],
			inbox: make(chan Message, n),
			U: make([]int, 0),
			
		}
	}

	t := 0
	for {
		var wg sync.WaitGroup
		
		for i := range noduri{
			wg.Add(1)

        	go func(i int) {
        	    defer wg.Done()
        	    broadcast(noduri, noduri[i], noduri[i].x, t)
        	}(i)

		}
		wg.Wait()
		for i := range noduri{
			noduri[i].U = noduri[i].U[:0]
			primeste_mesaj(noduri[i], n)
		}
		
		
		for _, nod := range noduri{
			maj, mult := majority(nod.U)
			nod.U = nod.U[:0]
			nod.maj = maj
			nod.mult = mult

		}	


		//runda 2
		
		leader := noduri[t]
		
		tie := leader.maj

		if leader.isByzantine{
			tie = 1 - tie
		}
		
		broadcast(noduri, leader, tie, 1)

		for _, nod := range noduri{
			msg := <-nod.inbox
			nod.tie = msg.Value
		}

		for _, nod := range noduri {

			if float64(nod.mult) > float64(n / 2 + s) {
				nod.x = nod.maj
			} else {
				nod.x = nod.tie
			}

		}


		if t > s + 1{
			fmt.Println(noduri[1].x)
			return
		}

		t++
	}




}