package main

import (
	"fmt"
	"math"
	"strings"
)

type Node struct {
	Name     string
	Value    int
	Leaf     bool
	Visited  bool
	Children []*Node
}

func leaf(name string, value int) *Node {
	return &Node{Name: name, Value: value, Leaf: true}
}

func branch(name string, children ...*Node) *Node {
	return &Node{Name: name, Children: children}
}

func alphaBeta(node *Node, alpha, beta int, maximizing bool, prefix string, isLast bool, pruned *[]string) int {
	node.Visited = true

	connector := "├──"
	childPrefix := prefix + "│   "
	if isLast {
		connector = "└──"
		childPrefix = prefix + "    "
	}

	role := "MIN"
	if maximizing {
		role = "MAX"
	}

	if node.Leaf {
		fmt.Printf("%s%s %s = %d\n", prefix, connector, node.Name, node.Value)
		return node.Value
	}

	fmt.Printf("%s%s %s [%s] alpha=%d beta=%d\n", prefix, connector, node.Name, role, alpha, beta)

	if maximizing {
		best := math.MinInt
		for i, child := range node.Children {
			value := alphaBeta(child, alpha, beta, false, childPrefix, i == len(node.Children)-1, pruned)
			if value > best {
				best = value
			}
			if best > alpha {
				alpha = best
			}
			if alpha >= beta {
				for _, sibling := range node.Children[i+1:] {
					*pruned = append(*pruned, fmt.Sprintf("%s -> %s", node.Name, sibling.Name))
				}
				fmt.Printf("%s%s prune remaining children at %s because alpha=%d >= beta=%d\n", prefix, connector, node.Name, alpha, beta)
				break
			}
		}
		node.Value = best
		fmt.Printf("%s%s %s resolved to %d\n", prefix, connector, node.Name, best)
		return best
	}

	best := math.MaxInt
	for i, child := range node.Children {
		value := alphaBeta(child, alpha, beta, true, childPrefix, i == len(node.Children)-1, pruned)
		if value < best {
			best = value
		}
		if best < beta {
			beta = best
		}
		if alpha >= beta {
			for _, sibling := range node.Children[i+1:] {
				*pruned = append(*pruned, fmt.Sprintf("%s -> %s", node.Name, sibling.Name))
			}
			fmt.Printf("%s%s prune remaining children at %s because alpha=%d >= beta=%d\n", prefix, connector, node.Name, alpha, beta)
			break
		}
	}
	node.Value = best
	fmt.Printf("%s%s %s resolved to %d\n", prefix, connector, node.Name, best)
	return best
}

func buildDemoTree() *Node {
	return branch("Root",
		branch("A",
			branch("A1", leaf("A1a", 3), leaf("A1b", 12)),
			branch("A2", leaf("A2a", 8), leaf("A2b", 2)),
		),
		branch("B",
			branch("B1", leaf("B1a", 4), leaf("B1b", 6)),
			branch("B2", leaf("B2a", 14), leaf("B2b", 5)),
		),
		branch("C",
			branch("C1", leaf("C1a", 7), leaf("C1b", 1)),
			branch("C2", leaf("C2a", 0), leaf("C2b", 9)),
		),
	)
}

func printSummary(node *Node, indent string) {
	if !node.Visited {
		fmt.Printf("%s%s [pruned]\n", indent, node.Name)
		return
	}

	if node.Leaf {
		fmt.Printf("%s%s = %d\n", indent, node.Name, node.Value)
		return
	}

	fmt.Printf("%s%s = %d\n", indent, node.Name, node.Value)
	for _, child := range node.Children {
		printSummary(child, indent+"  ")
	}
}

func main() {
	root := buildDemoTree()
	pruned := make([]string, 0)

	fmt.Println("Alpha-Beta pruning trace")
	fmt.Println(strings.Repeat("=", 30))
	result := alphaBeta(root, math.MinInt, math.MaxInt, true, "", true, &pruned)
	fmt.Println(strings.Repeat("=", 30))
	fmt.Printf("Best score: %d\n", result)

	if len(pruned) == 0 {
		fmt.Println("No branches were pruned.")
	} else {
		fmt.Println("Pruned branches:")
		for _, item := range pruned {
			fmt.Printf("- %s\n", item)
		}
	}

	fmt.Println()
	fmt.Println("Resolved tree values:")
	printSummary(root, "")
}
