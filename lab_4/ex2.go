//go:build app2

package main

import (
	"fmt"
	"sync"
)

type Msg struct {
	Value int
	Done  bool
}

func node(id int, in []<-chan Msg, out []chan<- Msg, isLeader *bool, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < len(out); i++ {
		out[i] <- Msg{Value: id, Done: false}

	}

	for {
		for i := 0; i < len(in); i++ {
			mesaj := <-in[i]
			if mesaj.Done {
				*isLeader = (mesaj.Value == id)

				out[i] <- mesaj
				return
			}
			if mesaj.Value == id {

				*isLeader = true
				out[i] <- Msg{Value: id, Done: true}
				return
			}

			if mesaj.Value > id {
				out[i] <- mesaj
			}
		}

	}
}

func RingFlooding(ids []int) int {
	n := len(ids)
	var wg sync.WaitGroup
	canale := make([]chan Msg, n+1)
	lideri := make([]bool, n)

	// vector<list>

	var mymap map[int][]int = make(map[int][]int)
	var mytr map[int][]int = make(map[int][]int)
	// 5: [3, 7 ,9]
	// 1: [3, 1]

	mymap[1] = []int{2, 4}
	mymap[2] = []int{3, 5}
	mymap[3] = []int{1, 6}
	mymap[4] = []int{5, 7}
	mymap[5] = []int{6, 8}
	mymap[6] = []int{2, 9}
	mymap[7] = []int{8, 10}
	mymap[8] = []int{9, 11}
	mymap[9] = []int{7, 12}
	mymap[10] = []int{11, 13}
	mymap[11] = []int{12, 14}
	mymap[12] = []int{10, 15}
	mymap[13] = []int{14, 1}
	mymap[14] = []int{15, 3}
	mymap[15] = []int{13, 4}

	mytr[1] = []int{3, 13}
	mytr[2] = []int{1, 6}
	mytr[3] = []int{2, 14}
	mytr[4] = []int{1, 15}
	mytr[5] = []int{2, 4}
	mytr[6] = []int{3, 5}
	mytr[7] = []int{4, 9}
	mytr[8] = []int{5, 7}
	mytr[9] = []int{6, 8}
	mytr[10] = []int{7, 12}
	mytr[11] = []int{8, 10}
	mytr[12] = []int{9, 11}
	mytr[13] = []int{10, 15}
	mytr[14] = []int{11, 13}
	mytr[15] = []int{12, 14}

	for i := 1; i <= n; i++ {
		canale[i] = make(chan Msg, n+1)
	}

	pozitie := make(map[int]int)

	for i, id := range ids {
		pozitie[id] = i
	}

	for i := 1; i <= n; i++ {
		slicemap := make([]chan<- Msg, 0)
		slicetr := make([]<-chan Msg, 0)

		for _, j := range mymap[i] {
			slicemap = append(slicemap, canale[j])
		}

		for _, j := range mytr[i] {
			slicetr = append(slicetr, canale[j])
		}

		p := pozitie[i]

		wg.Add(1)
		go node(i, slicetr, slicemap, &lideri[p], &wg)

	}

	wg.Wait()

	// pozitie := make(map[int]int)

	for i, id := range ids {
		if lideri[i] {
			return id
		}
	}

	return 0

}

func main() {
	ids := []int{8, 3, 14, 1, 11, 6, 15, 4, 9, 2, 13, 7, 5, 12, 10}
	fmt.Println("Lider:", RingFlooding(ids))

}
