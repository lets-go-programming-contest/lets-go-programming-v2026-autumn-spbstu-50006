package main

import (
	"bufio"
	"fmt"
	"os"
)

const (
	minTemperature = 15
	maxTemperature = 30
)

func main() {
	input := bufio.NewReader(os.Stdin)
	output := bufio.NewWriter(os.Stdout)

	var departments int
	if _, err := fmt.Fscan(input, &departments); err != nil {
		return
	}

	for range departments {
		var employees int
		if _, err := fmt.Fscan(input, &employees); err != nil {
			return
		}

		low, high := minTemperature, maxTemperature

		for range employees {
			var (
				sign  string
				limit int
			)

			if _, err := fmt.Fscan(input, &sign, &limit); err != nil {
				return
			}

			switch sign {
			case ">=":
				low = max(low, limit)
			case "<=":
				high = min(high, limit)
			}

			temperature := low
			if low > high {
				temperature = -1
			}

			if _, err := fmt.Fprintln(output, temperature); err != nil {
				return
			}
		}
	}

	_ = output.Flush()
}
