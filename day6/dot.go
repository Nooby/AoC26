package day6

import (
	"log"
	"os"
	"strconv"
)

func renderDot(graph map[int][]int) {
	if info, _ := os.Stat("misc"); !info.IsDir() {
		return
	}
	f, err := os.Create("misc/day6_graph.dot")
	if err != nil {
		log.Fatalf("Failed to open graph.dot: %v\n", err)
	}
	defer f.Close()
	start := ("graph Grid {\n" +
		"  1    [style=filled, fillcolor=red]\n" +
		"  2    [style=filled, fillcolor=green]\n" +
		"  3    [style=filled, fillcolor=blue]\n" +
		"  2026 [style=filled, fillcolor=magenta]\n")

	_, err = f.WriteString(start)
	if err != nil {
		log.Fatalf("Failed to write to graph.dot: %v\n", err)
	}
	for node, neighbors := range graph {
		for _, neighbor := range neighbors {
			_, err = f.WriteString("  " + strconv.Itoa(node) + " -- " + strconv.Itoa(neighbor) + "\n")
			if err != nil {
				log.Fatalf("Failed to write to graph.dot: %v\n", err)
			}
		}
	}

	_, err = f.WriteString("}\n")
	if err != nil {
		log.Fatalf("Failed to write to graph.dot: %v\n", err)
	}
}
