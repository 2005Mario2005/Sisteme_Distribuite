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
	for msg := range chs[id] {
		switch msg.tip {
		case "R1":
			clientCh <- Message{tip: "R2", val: x}
		case "W1":
			if id != 0 {
				chs[0] <- Message{tip: "W2", from: id, val: msg.val}
			} else {
				x = msg.val
				for i := 1; i < n; i++ {
					chs[i] <- Message{tip: "W3", val: x}
				}
				for i := 1; i < n; i++ {
					<-chs[0]
				}
				clientCh <- Message{tip: "W5"}
			}
		case "W2":
			x = msg.val
			for i := 1; i < n; i++ {
				chs[i] <- Message{tip: "W3", val: x}
			}
			for i := 1; i < n; i++ {
				<-chs[0]
			}
			chs[msg.from] <- Message{tip: "W5"}
		case "W3":
			x = msg.val
			chs[0] <- Message{tip: "W4", from: id}
		case "W5":
			clientCh <- Message{tip: "W5"}
		}
	}
}

func main() {
	file, err := os.Open("input_lab8_ex1.txt")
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
			<-clientCh
		}
	}

	for i := 0; i < n; i++ {
		close(chs[i])
	}
	wg.Wait()
}