package main

import (
	"fmt"
	"os"
	"sync"
)

type Message struct {
	tip string
	from int
	val  int
}

func node(id int, n int, chs []chan Message, clientCh chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	x := 0
	primary := 0
	for msg := range chs[id] {
		switch msg.tip {
		case "R1":
			clientCh <- Message{tip: "R2", val: x}
		case "W1":
			if id != primary {
				chs[primary] <- Message{tip: "W2", from: id}
				transfer := <-chs[id]
				x = transfer.val
				primary = id
				for i := 0; i < n; i++ {
					if i != id {
						chs[i] <- Message{tip: "NEW_PRIMARY", from: id}
					}
				}
				for i := 0; i < n-1; i++ {
					<-chs[id]
				}
			}
			x = msg.val
			clientCh <- Message{tip: "W3", from: id}
		case "W2":
			primary = msg.from
			chs[msg.from] <- Message{tip: "W2_ACK", val: x}
		case "NEW_PRIMARY":
			primary = msg.from
			chs[msg.from] <- Message{tip: "PRIMARY_ACK", from: id}
		case "SYNC":
			for i := 0; i < n; i++ {
				if i != id {
					chs[i] <- Message{tip: "W4", from: id, val: x}
				}
			}
			for i := 0; i < n-1; i++ {
				<-chs[id]
			}
			clientCh <- Message{tip: "SYNC_DONE"}
		case "W4":
			x = msg.val
			chs[msg.from] <- Message{tip: "W5", from: id}
		}
	}
}

func main() {
	file, err := os.Open("input_lab8_ex2.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()

	var n, m int
	fmt.Fscan(file, &n, &m)

	chs := make([]chan Message, n)
	for i := 0; i < n; i++ {
		chs[i] = make(chan Message, n+1)
	}
	clientCh := make(chan Message)

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go node(i, n, chs, clientCh, &wg)
	}

	currentPrimary := 0
	for i := 0; i < m; i++ {
		var op string
		fmt.Fscan(file, &op)
		if op == "R" {
			var id int
			fmt.Fscan(file, &id)
			chs[id] <- Message{tip: "R1"}
			res := <-clientCh
			fmt.Println(res.val)
		} else if op == "W" {
			var id, val int
			fmt.Fscan(file, &id, &val)
			chs[id] <- Message{tip: "W1", val: val}
			res := <-clientCh
			currentPrimary = res.from
		} else if op == "SYNC" {
			chs[currentPrimary] <- Message{tip: "SYNC"}
			<-clientCh
		}
	}

	for i := 0; i < n; i++ {
		close(chs[i])
	}
	wg.Wait()
}