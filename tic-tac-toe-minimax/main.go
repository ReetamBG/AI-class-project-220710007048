package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	human = "X"
	ai    = "O"
)

func printBoard(board [9]string) {
	fmt.Println()
	for row := 0; row < 3; row++ {
		cells := make([]string, 0, 3)
		for col := 0; col < 3; col++ {
			idx := row*3 + col
			if board[idx] == "" {
				cells = append(cells, strconv.Itoa(idx+1))
			} else {
				cells = append(cells, board[idx])
			}
		}
		fmt.Printf(" %s | %s | %s\n", cells[0], cells[1], cells[2])
		if row < 2 {
			fmt.Println("---+---+---")
		}
	}
	fmt.Println()
}

func winner(board [9]string) string {
	lines := [8][3]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
		{0, 4, 8}, {2, 4, 6},
	}

	for _, line := range lines {
		a, b, c := line[0], line[1], line[2]
		if board[a] != "" && board[a] == board[b] && board[b] == board[c] {
			return board[a]
		}
	}

	for _, cell := range board {
		if cell == "" {
			return ""
		}
	}

	return "draw"
}

func score(board [9]string, depth int) int {
	switch winner(board) {
	case ai:
		return 10 - depth
	case human:
		return depth - 10
	default:
		return 0
	}
}

func minimax(board [9]string, depth int, maximizing bool) int {
	result := winner(board)
	if result != "" {
		return score(board, depth)
	}

	if maximizing {
		best := -1000
		for i := 0; i < 9; i++ {
			if board[i] == "" {
				board[i] = ai
				candidate := minimax(board, depth+1, false)
				board[i] = ""
				if candidate > best {
					best = candidate
				}
			}
		}
		return best
	}

	best := 1000
	for i := 0; i < 9; i++ {
		if board[i] == "" {
			board[i] = human
			candidate := minimax(board, depth+1, true)
			board[i] = ""
			if candidate < best {
				best = candidate
			}
		}
	}
	return best
}

func bestMove(board [9]string) int {
	bestScore := -1000
	move := -1
	for i := 0; i < 9; i++ {
		if board[i] == "" {
			board[i] = ai
			score := minimax(board, 0, false)
			board[i] = ""
			if score > bestScore {
				bestScore = score
				move = i
			}
		}
	}
	return move
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	board := [9]string{}

	fmt.Println("Tic-Tac-Toe using Minimax algorithm")
	fmt.Println("You are X. The AI is O.")
	fmt.Println("Choose cells using numbers 1-9 as shown below.")
	printBoard(board)

	for {
		for {
			fmt.Print("Pick your move (1-9): ")
			line, _ := reader.ReadString('\n')
			line = strings.TrimSpace(line)
			position, err := strconv.Atoi(line)
			if err != nil || position < 1 || position > 9 {
				fmt.Println("Enter a valid number from 1 to 9.")
				continue
			}

			idx := position - 1
			if board[idx] != "" {
				fmt.Println("That cell is already taken.")
				continue
			}

			board[idx] = human
			break
		}

		printBoard(board)
		if result := winner(board); result != "" {
			switch result {
			case human:
				fmt.Println("You win.")
			case ai:
				fmt.Println("AI wins.")
			default:
				fmt.Println("It is a draw.")
			}
			return
		}

		move := bestMove(board)
		if move == -1 {
			fmt.Println("It is a draw.")
			return
		}

		board[move] = ai
		fmt.Printf("AI chooses cell %d\n", move+1)
		printBoard(board)

		if result := winner(board); result != "" {
			switch result {
			case human:
				fmt.Println("You win.")
			case ai:
				fmt.Println("AI wins.")
			default:
				fmt.Println("It is a draw.")
			}
			return
		}
	}
}
