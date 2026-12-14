package main

import (
	"fmt"
	"math/rand"
	"os"
)

type Message struct {
	from int
}

func node(id int, state string, neighbors []int, inboxes []chan Message, sendPhase chan bool, recvPhase chan bool, sendDone chan int, recvDone chan bool) {
	for active := range sendPhase {
		if !active {
			return
		}

		sent := 0
		if state == "I" && len(neighbors) > 0 {
			target := neighbors[rand.Intn(len(neighbors))]
			inboxes[target] <- Message{from: id}
			sent = 1
		}
		sendDone <- sent

		<-recvPhase
		received := false
		for {
			select {
			case <-inboxes[id]:
				received = true
			default:
				goto doneDrain
			}
		}
	doneDrain:
		if received {
			state = "I"
		}
		recvDone <- (state == "I")
	}
}

func main() {
	file, err := os.Open("input_SD_lab10_ex1.txt")
	if err != nil {
		fmt.Println("Eroare la deschiderea fisierului:", err)
		return
	}
	defer file.Close()

	var n, m, s int
	fmt.Fscan(file, &n, &m, &s)

	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Fscan(file, &u, &v)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	inboxes := make([]chan Message, n)
	sendPhase := make([]chan bool, n)
	recvPhase := make([]chan bool, n)
	sendDone := make(chan int, n)
	recvDone := make(chan bool, n)

	for i := 0; i < n; i++ {
		inboxes[i] = make(chan Message, n)
		sendPhase[i] = make(chan bool)
		recvPhase[i] = make(chan bool)
		initialState := "S"
		if i == s {
			initialState = "I"
		}
		go node(i, initialState, adj[i], inboxes, sendPhase[i], recvPhase[i], sendDone, recvDone)
	}

	rounds := 0
	totalMessages := 0
	infectedCount := 1

	for infectedCount < n {
		rounds++

		for i := 0; i < n; i++ {
			sendPhase[i] <- true
		}
		for i := 0; i < n; i++ {
			totalMessages += <-sendDone
		}

		for i := 0; i < n; i++ {
			recvPhase[i] <- true
		}
		infectedCount = 0
		for i := 0; i < n; i++ {
			if <-recvDone {
				infectedCount++
			}
		}
	}

	for i := 0; i < n; i++ {
		sendPhase[i] <- false
	}

	fmt.Println(rounds)
	fmt.Println(totalMessages)
}