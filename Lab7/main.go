package main

import (
	"fmt"
	"math/rand"
	"os"
	"sync"
)

type Message struct {
	sendID int
	round int
	val int
}

type Node struct {
	id int
	x int
	s int
	n int
	isByz bool
	inbox chan Message
}

type Barrier struct {
	mu sync.Mutex
	cond *sync.Cond
	count int
	total int
	gen int
}

func NewBarrier(n int) *Barrier {
	b := &Barrier{total: n}
	b.cond = sync.NewCond(&b.mu)
	return b
}

func (b *Barrier) Wait() {
	b.mu.Lock()
	defer b.mu.Unlock()
	gen := b.gen
	b.count++
	if b.count == b.total {
		b.count = 0
		b.gen++
		b.cond.Broadcast()
		return
	}
	for gen == b.gen {
		b.cond.Wait()
	}
}

func (node *Node) BcastState(nodes []*Node) {
	for _, target := range nodes {
		target.inbox <- Message{
			sendID: node.id,
			round: 1,
			val: node.x,
		}
	}
}

func (node *Node) MaliciousBcastState(nodes []*Node) {
	for _, target := range nodes {
		target.inbox <- Message{
			sendID: node.id,
			round: 1,
			val: rand.Intn(2),
		}
	}
}

func (node *Node) BcastTie(nodes []*Node, majority int) {
	for _, target := range nodes {
		target.inbox <- Message{
			sendID: node.id,
			round: 2,
			val:majority,
		}
	}
}

func (node *Node) MaliciousBcastTie(nodes []*Node) {
	for _, target := range nodes {
		target.inbox <- Message{
			sendID: node.id,
			round: 2,
			val: rand.Intn(2),
		}
	}
}

func (node *Node) Run(nodes []*Node, barrier *Barrier, wg *sync.WaitGroup) {
	defer wg.Done()
	for t := 0; t <= node.s+1; t++ {
		if node.isByz {
			node.MaliciousBcastState(nodes)
		} else {
			node.BcastState(nodes)
		}

		ones := 0
		for i := 0; i < node.n; i++ {
			msg := <-node.inbox
			if msg.val == 1 {
				ones++
			}
		}

		majority := 0
		mult := node.n - ones
		if ones >= node.n/2+1 {
			majority = 1
			mult = ones
		}

		barrier.Wait()

		leader := t % node.n
		if node.id == leader {
			if node.isByz {
				node.MaliciousBcastTie(nodes)
			} else {
				node.BcastTie(nodes, majority)
			}
		}

		tieMsg := <-node.inbox

		if !node.isByz {
			if mult > node.n/2+node.s {
				node.x = majority
			} else {
				node.x = tieMsg.val
			}
		}

		barrier.Wait()
	}
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("eroare deschidere fisier:", err)
		return
	}
	defer file.Close()

	var n, s int
	if _, err := fmt.Fscan(file, &n, &s); err != nil {
		return
	}

	vals := make([]int, 0, n)
	for len(vals) < n {
		var token string
		if _, err := fmt.Fscan(file, &token); err != nil {
			break
		}
		for _, ch := range token {
			if (ch == '0' || ch == '1') && len(vals) < n {
				vals = append(vals, int(ch-'0'))
			}
		}
	}

	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{
			id:    i,
			x:     vals[i],
			s:     s,
			n:     n,
			inbox: make(chan Message, n),
		}
	}

	perm := rand.Perm(n)
	for i := 0; i < s; i++ {
		nodes[perm[i]].isByz = true
	}

	barrier := NewBarrier(n)
	var wg sync.WaitGroup
	wg.Add(n)

	for _, node := range nodes {
		go node.Run(nodes, barrier, &wg)
	}

	wg.Wait()

	for _, node := range nodes {
		if !node.isByz {
			fmt.Println(node.x)
			break
		}
	}
}