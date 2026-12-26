package day6

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

func renderDot(graph map[int][]int, directory string) (err error) {
	info, err := os.Stat(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("stat graph directory: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("graph output path %q is not a directory", directory)
	}

	f, err := os.Create(filepath.Join(directory, "day6_graph.dot")) //nolint:gosec // directory is not user input
	if err != nil {
		return fmt.Errorf("create graph.dot: %w", err)
	}

	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close graph.dot: %w", closeErr))
		}
	}()

	start := ("graph Grid {\n" +
		"  1    [style=filled, fillcolor=red]\n" +
		"  2    [style=filled, fillcolor=green]\n" +
		"  3    [style=filled, fillcolor=blue]\n" +
		"  2026 [style=filled, fillcolor=magenta]\n")

	_, err = f.WriteString(start)
	if err != nil {
		return fmt.Errorf("write graph.dot: %w", err)
	}

	for node, neighbors := range graph {
		for _, neighbor := range neighbors {
			_, err = f.WriteString("  " + strconv.Itoa(node) + " -- " + strconv.Itoa(neighbor) + "\n")
			if err != nil {
				return fmt.Errorf("write graph.dot: %w", err)
			}
		}
	}

	_, err = f.WriteString("}\n")
	if err != nil {
		return fmt.Errorf("write graph.dot: %w", err)
	}

	return nil
}
