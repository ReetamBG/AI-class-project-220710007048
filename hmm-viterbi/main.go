package main

import (
	"fmt"
	"math"
	"strings"
)

type Model struct {
	States       []string
	Observations []string
	StartProb    []float64
	TransProb    [][]float64
	EmitProb     [][]float64
}

func viterbi(model Model, obs []int) ([]int, [][]float64, [][]int) {
	stateCount := len(model.States)
	timeCount := len(obs)

	score := make([][]float64, stateCount)
	back := make([][]int, stateCount)
	for i := range score {
		score[i] = make([]float64, timeCount)
		back[i] = make([]int, timeCount)
		for t := range score[i] {
			score[i][t] = math.Inf(-1)
			back[i][t] = -1
		}
	}

	for state := 0; state < stateCount; state++ {
		score[state][0] = math.Log(model.StartProb[state]) + math.Log(model.EmitProb[state][obs[0]])
	}

	for t := 1; t < timeCount; t++ {
		for current := 0; current < stateCount; current++ {
			bestScore := math.Inf(-1)
			bestPrev := 0
			for prev := 0; prev < stateCount; prev++ {
				candidate := score[prev][t-1] + math.Log(model.TransProb[prev][current]) + math.Log(model.EmitProb[current][obs[t]])
				if candidate > bestScore {
					bestScore = candidate
					bestPrev = prev
				}
			}
			score[current][t] = bestScore
			back[current][t] = bestPrev
		}
	}

	lastState := 0
	lastScore := math.Inf(-1)
	for state := 0; state < stateCount; state++ {
		if score[state][timeCount-1] > lastScore {
			lastScore = score[state][timeCount-1]
			lastState = state
		}
	}

	path := make([]int, timeCount)
	path[timeCount-1] = lastState
	for t := timeCount - 1; t > 0; t-- {
		path[t-1] = back[path[t]][t]
	}

	return path, score, back
}

func printModel(model Model) {
	fmt.Println("Hidden Markov Model demo")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("States:", strings.Join(model.States, ", "))
	fmt.Println("Observations:", strings.Join(model.Observations, ", "))
	fmt.Println()
	fmt.Println("Start probabilities:")
	for i, state := range model.States {
		fmt.Printf("  %-8s %.3f\n", state, model.StartProb[i])
	}
	fmt.Println()
	fmt.Println("Transition matrix:")
	for i, state := range model.States {
		fmt.Printf("  from %-8s", state)
		for _, value := range model.TransProb[i] {
			fmt.Printf(" %.3f", value)
		}
		fmt.Println()
	}
	fmt.Println()
	fmt.Println("Emission matrix:")
	for i, state := range model.States {
		fmt.Printf("  %-8s", state)
		for _, value := range model.EmitProb[i] {
			fmt.Printf(" %.3f", value)
		}
		fmt.Println()
	}
	fmt.Println(strings.Repeat("=", 50))
}

func printTable(model Model, obs []int, score [][]float64, back [][]int) {
	fmt.Println("Viterbi log-probability table")
	for t, obsIndex := range obs {
		fmt.Printf("t=%d obs=%s\n", t, model.Observations[obsIndex])
		for state := range model.States {
			fmt.Printf("  %-8s score=%9.4f", model.States[state], score[state][t])
			if t > 0 {
				fmt.Printf(" back=%s", model.States[back[state][t]])
			}
			fmt.Println()
		}
		fmt.Println()
	}
}

func main() {
	model := Model{
		States:       []string{"Rainy", "Sunny", "Cloudy"},
		Observations: []string{"walk", "shop", "clean"},
		StartProb:    []float64{0.5, 0.3, 0.2},
		TransProb: [][]float64{
			{0.6, 0.2, 0.2},
			{0.3, 0.5, 0.2},
			{0.2, 0.3, 0.5},
		},
		EmitProb: [][]float64{
			{0.1, 0.4, 0.5},
			{0.6, 0.3, 0.1},
			{0.3, 0.4, 0.3},
		},
	}

	observed := []int{0, 1, 2, 0}

	printModel(model)
	path, score, back := viterbi(model, observed)
	printTable(model, observed, score, back)

	fmt.Println("Most likely hidden state path:")
	for i, stateIndex := range path {
		fmt.Printf("  t=%d -> %-8s for %s\n", i, model.States[stateIndex], model.Observations[observed[i]])
	}
}
