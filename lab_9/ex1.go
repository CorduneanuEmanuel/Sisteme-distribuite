//go:build app1

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Operatie struct {
	Type  string
	Poz   int
	Char  rune
	ID    int
}

type Message struct {
	Type string
	From int
	Op   Operatie
	Poz  int
	Char rune
	Text string
}

func aplica(doc []rune, op Operatie) []rune {
	if op.Type == "INS" {
		doc = append(doc, 0)
		copy(doc[op.Poz+1:], doc[op.Poz:])
		doc[op.Poz] = op.Char
	} else if op.Type == "DEL" {
		doc = append(doc[:op.Poz], doc[op.Poz+1:]...)
	}

	return doc
}


func IT(op1 Operatie, op2 Operatie) Operatie {

	if op1.Type == "NOOP" || op2.Type == "NOOP" {
		return op1
	}

	if op1.Type == "INS" && op2.Type == "INS" {
		if op2.Poz < op1.Poz ||
			(op2.Poz == op1.Poz && op2.ID < op1.ID) {
			op1.Poz++
		}

	} else if op1.Type == "INS" && op2.Type == "DEL" {

		if op2.Poz < op1.Poz {
			op1.Poz--
		}

	} else if op1.Type == "DEL" && op2.Type == "INS" {

		if op2.Poz <= op1.Poz {
			op1.Poz++
		}

	} else if op1.Type == "DEL" && op2.Type == "DEL" {

		if op2.Poz < op1.Poz {
			op1.Poz--
		} else if op2.Poz == op1.Poz {
			op1.Type = "NOOP"
		}
	}


	if op1.Type == "NOOP" || op2.Type == "NOOP" {
		return op1
	}

	return op1
}

func node(id int, canale []chan Message, n int) {

	doc := []rune("")
	buffer := []Operatie{}

	for {
		msg := <-canale[id]

		switch msg.Type {
		case "INS":

			op := Operatie{
				Type: "INS",
				Poz:  msg.Poz,
				Char: msg.Char,
				ID:   id,
			}

			doc = aplica(doc, op)
			buffer = append(buffer, op)

			canale[msg.From] <- Message{
				Type: "DONE",
			}

		case "DEL":

			op := Operatie{
				Type: "DEL",
				Poz:  msg.Poz,
				ID:   id,
			}

			doc = aplica(doc, op)
			buffer = append(buffer, op)

			canale[msg.From] <- Message{
				Type: "DONE",
			}

		case "READ":

			canale[msg.From] <- Message{
				Type: "READ_DONE",
				Text: string(doc),
			}

		case "UPDATE":

			s := msg.Op
			buffer_nou := []Operatie{}

			for _, l := range buffer {

				buffer_nou = append(buffer_nou, IT(l, s))
				s = IT(s, l)

			}

			buffer = buffer_nou
			doc = aplica(doc, s)

			canale[n] <- Message{
				Type: "ACK",
				From: id,
			}

		case "SYNC":

			for _, op := range buffer {

				canale[n] <- Message{
					Type: "OP",
					From: id,
					Op:   op,
				}

				<-canale[id]
			}

			buffer = []Operatie{}

			canale[msg.From] <- Message{
				Type: "SYNC_DONE",
			}
		}
	}
}


func server(n int, canale []chan Message) {

	doc := []rune("")

	for {

		msg := <-canale[n]

		switch msg.Type {
		case "OP":

			doc = aplica(doc, msg.Op)
			for i := 0; i < n; i++ {

				if i != msg.From {

					canale[i] <- Message{
						Type: "UPDATE",
						From: n,
						Op:   msg.Op,
					}

				}
			}


			for i := 0; i < n-1; i++ {
				<-canale[n]
			}

			canale[msg.From] <- Message{
				Type: "DONE",
			}
		}
	}
}

func main() {

	file, err := os.Open("ex1.txt")

	// var lista_adiacenta[][] int


	if err != nil {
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

	canale := make([]chan Message, n+2)
	for i := range canale {
		canale[i] = make(chan Message, n+1)
	}


	for i := 0; i < n; i++ {
		go node(i, canale, n)
	}
	go server(n, canale)


	id_server := n + 1

	for i := 0; i < m; i++{
		if scanner.Scan() {
			linie := strings.Fields(scanner.Text())

			if linie[0] == "INS"{
				id, _ := strconv.Atoi(linie[1])
				Poz, _ := strconv.Atoi(linie[2])

				char := []rune(linie[3])[0]

				canale[id] <- Message{
					Type: "INS",
					From: id_server,
					Poz:  Poz,
					Char: char,
				}

				<-canale[id_server]
			}else if linie[0] == "DEL"{
				id, _ := strconv.Atoi(linie[1])
				Poz, _ := strconv.Atoi(linie[2])

				canale[id] <- Message{
					Type: "DEL",
					From: id_server,
					Poz:  Poz,
				}

				<-canale[id_server]
			}else if linie[0] == "READ"{
				id, _ := strconv.Atoi(linie[1])

				canale[id] <- Message{
					Type: "READ",
					From: id_server,
				}

				raspuns := <-canale[id_server]

				fmt.Println(raspuns.Text)
			}else if linie[0] == "SYNC"{
				for id := 0; id < n; id++ {

					canale[id] <- Message{
						Type: "SYNC",
						From: id_server,
					}

					<-canale[id_server]
				}
			}

		}
	}
}
