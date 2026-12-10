package main

import (
	"fmt"
	"os"
	"slices"
	"sync"
)

type operation struct {
	tip   string
	pos   int
	char  rune
	cl_ID int
}

type Message struct {
	tip   string
	op    operation
	ack   chan struct{}
	reply chan string
}

func IT(o1, o2 operation) operation {
	if o1.tip == "NOop" || o2.tip == "NOop" {
		return o1
	}
	if o1.tip == "INS" && o2.tip == "INS" {
		if o2.pos < o1.pos || (o2.pos == o1.pos && o2.cl_ID < o1.cl_ID) {
			o1.pos++
		}
	} else if o1.tip == "INS" && o2.tip == "DEL" {
		if o2.pos < o1.pos {
			o1.pos--
		}
	} else if o1.tip == "DEL" && o2.tip == "INS" {
		if o2.pos <= o1.pos {
			o1.pos++
		}
	} else if o1.tip == "DEL" && o2.tip == "DEL" {
		if o2.pos < o1.pos {
			o1.pos--
		} else if o2.pos == o1.pos {
			o1.tip = "NOop"
		}
	}
	return o1
}

func applyop(doc []rune, op operation) []rune {
	switch op.tip {
	case "INS":
		return slices.Insert(doc, op.pos, op.char)
	case "DEL":
		return slices.Delete(doc, op.pos, op.pos+1)
	default:
		return doc
	}
}

func runServer(inbox chan Message, clientChs []chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	var doc []rune
	for msg := range inbox {
		doc = applyop(doc, msg.op)
		for id, ch := range clientChs {
			if id != msg.op.cl_ID {
				ch <- Message{tip: "REMOTE", op: msg.op}
			}
		}
		msg.ack <- struct{}{}
	}
}

func runClient(id int, inbox chan Message, serverCh chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	var doc []rune
	var buffer []operation
	for msg := range inbox {
		switch msg.tip {
		case "LOCAL":
			op := msg.op
			op.cl_ID = id
			doc = applyop(doc, op)
			buffer = append(buffer, op)
		case "READ":
			msg.reply <- string(doc)
		case "SYNC":
			for _, op := range buffer {
				ack := make(chan struct{})
				serverCh <- Message{op: op, ack: ack}
				<-ack
			}
			buffer = nil
			msg.ack <- struct{}{}
		case "REMOTE":
			s := msg.op
			for i, l := range buffer {
				buffer[i] = IT(l, s)
				s = IT(s, l)
			}
			doc = applyop(doc, s)
		}
	}
}

func main() {
	file, err := os.Open("input_SD_lab9_2.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var n, m int
	fmt.Fscan(file, &n, &m)

	serverCh := make(chan Message)
	clientChs := make([]chan Message, n)
	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		clientChs[i] = make(chan Message)
	}

	wg.Add(1)
	go runServer(serverCh, clientChs, &wg)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go runClient(i, clientChs[i], serverCh, &wg)
	}

	for i := 0; i < m; i++ {
		var cmd string
		fmt.Fscan(file, &cmd)
		switch cmd {
		case "INS":
			var id, pos int
			var ch string
			fmt.Fscan(file, &id, &pos, &ch)
			clientChs[id] <- Message{
				tip: "LOCAL",
				op:  operation{tip: "INS", pos: pos, char: []rune(ch)[0]},
			}
		case "DEL":
			var id, pos int
			fmt.Fscan(file, &id, &pos)
			clientChs[id] <- Message{
				tip: "LOCAL",
				op:  operation{tip: "DEL", pos: pos},
			}
		case "READ":
			var id int
			fmt.Fscan(file, &id)
			reply := make(chan string)
			clientChs[id] <- Message{tip: "READ", reply: reply}
			fmt.Printf("\"%s\"\n", <-reply)
		case "SYNC":
			for id := 0; id < n; id++ {
				ack := make(chan struct{})
				clientChs[id] <- Message{tip: "SYNC", ack: ack}
				<-ack
			}
		}
	}

	close(serverCh)
	for i := 0; i < n; i++ {
		close(clientChs[i])
	}
	wg.Wait()
}
