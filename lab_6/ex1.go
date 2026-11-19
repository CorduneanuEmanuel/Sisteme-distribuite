//go:build app1

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"math/rand"
)

type Info struct {
	ID int
	Value int
}

type Memory map[Info]struct {}

type Node struct {
	ID int
	Neighbors [] int
	M Memory
	Crashed bool
}

func diametru (adj [][] int) int {
	
	n := len(adj)
	diam := 0

	for src := 0; src < n; src ++ {
		// BFS din nodul src
		dist := make ([]int , n)
		for i := range dist {
			dist[i] = -1
		}

		dist[src] = 0
		queue := [] int{src}
		for len(queue) > 0 {
			u := queue [0]
			queue = queue [1:]
			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append (queue , v)
				}
			}
		}
		for _, d := range dist {
			if d == -1 {
				return -1 // avem un nod la care nu putem ajunge din src
			}
			if d > diam {
				diam = d
			}
		}
	}
	
	return diam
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
	var n, s int
	if scanner.Scan() {
		// n, _ = strconv.Atoi(scanner.Text())
		linie := strings.Split(scanner.Text(), " ")
		n, _ = strconv.Atoi(linie[0])
		s, _ = strconv.Atoi(linie[1])
	}
	
	// lista_adiacenta = make([][]int, n)
	
	


	tokeni := make([]int, n)
	if scanner.Scan(){
		linie_token := strings.Split(scanner.Text(), " ")	

		for i := 0; i < n; i++{
			tokeni[i], _ = strconv.Atoi(linie_token[i])
	
		}
	}

	noduri := make([]Node, n)
	adj := make([][]int, n)

	for i := 0; i < n; i++ {
		noduri[i] = Node{ID: i, M:  Memory{Info{ID: i, Value: tokeni[i]}: {}}}

		if scanner.Scan() {
			veciniStr := strings.Split(scanner.Text(), " ")
			for _, vstr := range veciniStr {
				v, _ := strconv.Atoi(vstr)
				
				noduri[i].Neighbors = append(noduri[i].Neighbors, v)
				adj[i] = append(adj[i], v)
				
			}
		}
	}

	diam := diametru(adj)
	t := 0
	crash_count := 0

	for {
		nod_crash := -1
		if crash_count < s && rand.Intn(2) == 1 {
			var active []int
			for i := 0; i < n; i++ {
				if !noduri[i].Crashed {
					active = append(active, i)
				}
			}
			if len(active) > 1 {
				nod_crash = active[rand.Intn(len(active))]
			}
		}

		inbox := make([]Memory, n)
		for i := 0; i < n; i++ {
			
			inbox[i] = make(Memory)
		}



		for i := 0; i < n; i++ {
			
			if noduri[i].Crashed {
				continue
			}

			

			for _, vecin := range noduri[i].Neighbors {
				if !noduri[vecin].Crashed {
					for info := range noduri[i].M {
						inbox[vecin][info] = struct{}{}
					}
				}
			}

			if i == nod_crash {
				
				// for _, vecin := range noduri[i].Neighbors {
				// 	if !noduri[vecin].Crashed {
				// 		for info := range noduri[i].M {
				// 			inbox[vecin][info] = struct{}{}
				// 		}
				// 	}
				// }
				noduri[i].Crashed = true
				crash_count++
				// continue
			}

		}

		for i := 0; i < n; i++ {
			if noduri[i].Crashed {
				continue
			}
			for info := range inbox[i] {
				noduri[i].M[info] = struct{}{}
			}
		}

		if t > (s + 1) * diam {
			break
		}

		t++
	}


	var nodCorect *Node
	for i := 0; i < n; i++ {
		if !noduri[i].Crashed {
			nodCorect = &noduri[i]
			break
		}
	}


	rezultat := make([]Info, 0, len(nodCorect.M))
	for info := range nodCorect.M {
		rezultat = append(rezultat, info)
	}
	fmt.Printf("Diametrul grafului: %d\n", diam)
	fmt.Printf("Algoritmul s-a oprit la iteratia: %d\n", t)
	for _, info := range rezultat {
		fmt.Printf("(%d, %d) ", info.ID, info.Value)
	}




}