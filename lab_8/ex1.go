//go:build app1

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
	Reply int 
}

func node(id int, canale []chan Message) {
    x := 0

    for {
        msg := <-canale[id]

        switch msg.Type {
        case "READ":
            canale[msg.From] <- Message{
                Type:  "READ_COMPLET",
                From:  id,
                Value: x,
            }
        case "WRITE":
            if id != 0 {
                canale[0] <- Message{
                    Type:  "WRITE",
                    From:  msg.From,
                    Value: msg.Value,
                }
            } else {
                x = msg.Value

                for i := 1; i < len(canale) - 1; i++ {
                    canale[i] <- Message{
                        Type:  "UPDATE",
                        From:  0,
                        Value: x,
                    }
                }

				for i := 1; i < len(canale) - 1; i++ {
                	<-canale[0]
                }

                canale[msg.From] <- Message{
                    Type: "DONE",
                    From: 0,	
                }
            }

        case "UPDATE":
            x = msg.Value

            canale[0] <- Message{
                Type: "ACK",
                From: id,
            }

		// case "ACK":
			
		// case "DONE":
        }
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
			id, _ := strconv.Atoi(linie[1])
			if linie[0] == "R"{
				canale[id] <- Message{
                	Type: "READ",
                	From: n,
				}
			raspuns := <-canale[n]
			fmt.Println(raspuns.Value, raspuns.Type)
			}else if linie[0] == "W"{
				val, _ := strconv.Atoi(linie[2])
					canale[id] <- Message{
            	 	Type: "WRITE",
            	 	From: n,
					Value: val,
				}
				raspuns := <-canale[n]
				fmt.Println(raspuns.Type)
			}

		}
	}


}