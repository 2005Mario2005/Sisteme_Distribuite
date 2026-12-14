package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
)

type Edge struct {
	u, v int
}

type Result struct {
	id  int
	val float64
}

func node(id int, val float64, cmdChan chan int, msgChans []chan float64, iterDone chan bool, results chan Result) {
	for partner := range cmdChan {
		if partner == -1 {
			results <- Result{id: id, val: val}
			return
		}
		msgChans[partner] <- val
		otherVal := <-msgChans[id]
		val = (val + otherVal) / 2.0
		iterDone <- true
	}
}

func main() {
	file, err := os.Open("input_SD_lab10_ex2.txt")
	if err != nil {
		fmt.Println("Eroare la deschiderea fisierului:", err)
		return
	}
	defer file.Close()

	var n, m, k int
	fmt.Fscan(file, &n, &m, &k)

	initialVals := make([]float64, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(file, &initialVals[i])
	}

	edges := make([]Edge, m)
	for i := 0; i < m; i++ {
		fmt.Fscan(file, &edges[i].u, &edges[i].v)
	}

	cmdChans := make([]chan int, n)
	msgChans := make([]chan float64, n)
	iterDone := make(chan bool, 2)
	results := make(chan Result, n)

	for i := 0; i < n; i++ {
		cmdChans[i] = make(chan int)
		msgChans[i] = make(chan float64, 1)
		go node(i, initialVals[i], cmdChans[i], msgChans, iterDone, results)
	}

	for iter := 0; iter < k; iter++ {
		e := edges[rand.Intn(m)]
		cmdChans[e.u] <- e.v
		cmdChans[e.v] <- e.u
		<-iterDone
		<-iterDone
	}

	finalVals := make([]float64, n)
	for i := 0; i < n; i++ {
		cmdChans[i] <- -1
	}
	for i := 0; i < n; i++ {
		res := <-results
		finalVals[res.id] = res.val
	}

	consensus := true
	minVal, maxVal := finalVals[0], finalVals[0]
	for i := 1; i < n; i++ {
		if finalVals[i] < minVal {
			minVal = finalVals[i]
		}
		if finalVals[i] > maxVal {
			maxVal = finalVals[i]
		}
	}
	if math.Abs(maxVal-minVal) > 1e-4 {
		consensus = false
	}

	if consensus {
		fmt.Printf("Consens: %.4f\n", finalVals[0])
	} else {
		for i := 0; i < n; i++ {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.4f", finalVals[i])
		}
		fmt.Println()
	}
}