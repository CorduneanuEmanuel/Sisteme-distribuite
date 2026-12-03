//go:build app2

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	// "math/rand"
	// "time"
	// "sync"
	"strings"
)


type Message struct {
    Type  string
    From  int
    Value int
	Reply chan Message 
}

func node(id int, canale []chan Message) {
    x := 0
	lider := 0

    for {
        msg := <-canale[id]

        switch msg.Type {
        case "READ":
            msg.Reply <- Message{
                Type:  "READ_COMPLET",
                From:  id,
                Value: x,
            }
        case "WRITE":
			if id != lider{
				r := make(chan Message, 1)

				canale[lider] <- Message{
					Type:  "GET_STATE",
					From:  id,
					Reply: r,
				}
				
				raspuns := <-r
				x = raspuns.Value
				
				lider = id
			
				for i := 0; i < len(canale) - 1; i++ {
					if i != id {
						r := make(chan Message, 1)

						canale[i] <- Message{
							Type:  "SET_LIDER",
							From:  id,
							Value: id,
							Reply: r,
						}

						<-r
					}
				}

			}
            x = msg.Value
			msg.Reply <- Message{
				Type: "DONE",
				From: id,
			}


            
		case "SET_LIDER":
			lider = msg.Value
			msg.Reply <- Message{
				Type: "ACK",
				From: id,
			}

        case "UPDATE":
            x = msg.Value

            msg.Reply <- Message{
                Type: "ACK",
                From: id,
            }

		case "SYNC":
			val := x

			if lider != id {
				r := make(chan Message, 1)

				canale[lider] <- Message{
					Type:  "GET_STATE",
					From:  id,
					Reply: r,
				}

				raspuns := <-r
				val = raspuns.Value
			}

			x = val

			for i := 0; i < len(canale) - 1; i++ {
				if i != id {
					r := make(chan Message, 1)

					canale[i] <- Message{
						Type:  "UPDATE",
						From:  id,
						Value: val,
						Reply: r,
					}

					<-r
				}
			}
			
			msg.Reply <- Message{
				Type: "DONE",
				From: id,
			}

		
		case "GET_STATE":
			msg.Reply <- Message{
				Type:  "STATE",
				From:  id,
				Value: x,
			}
		
		
		case "SET_STATE":
			x = msg.Value

			canale[msg.From] <- Message{
				Type: "DONE TRANSFER",
				From: id,
			}
		// case "ACK":
			
		// case "DONE":
        }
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
	var n, m int
	if scanner.Scan() {
		// n, _ = strconv.Atoi(scanner.Text())
		linie := strings.Fields(scanner.Text())
		n, _ = strconv.Atoi(linie[0])
		m, _ = strconv.Atoi(linie[1])
	}

	canale := make([]chan Message, n+1)
	for i := range canale {
    	canale[i] = make(chan Message, n+1)
	}

	for i := range n{
		go node(i, canale)
	}

	for i := 0; i < m; i++{
		if scanner.Scan(){
			linie := strings.Fields(scanner.Text())
			if linie[0] == "R"{
				id, _ := strconv.Atoi(linie[1])

				r := make(chan Message, 1)
				canale[id] <- Message{
                	Type: "READ",
                	From: n,
					Reply: r,
				}
			raspuns := <-r
			fmt.Println(raspuns.Value, raspuns.Type)
			}else if linie[0] == "W"{
				id, _ := strconv.Atoi(linie[1])
				val, _ := strconv.Atoi(linie[2])
				r := make(chan Message, 1)
				canale[id] <- Message{
            	 	Type: "WRITE",
            	 	From: n,
					Value: val,
					Reply: r,
				}
				

				raspuns := <-r
				fmt.Println(raspuns.Type)
			}else if linie[0] == "SYNC"{
				r := make(chan Message, 1)
				canale[0] <- Message{
					Type:  "SYNC",
					From:  n,
					Reply: r,
				}

				raspuns := <-r
				fmt.Println(raspuns.Type)

			}
			

		}
	}


}