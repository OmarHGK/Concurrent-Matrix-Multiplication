package main

import (
	"fmt"
	"sync"
)

type Matrix [][]int

func MultiplyMatrix(m1, m2 Matrix) Matrix {
	m1Rows := len(m1)
	m1Cols := len(m1[0])
	m2Rows := len(m2)
	m2Cols := len(m2[0])

	if m1Cols != m2Rows {
		panic("Can't Compute A x B; Number of columns not equal number of rows")

	}

	result := make(Matrix, m1Rows)
	for i := range result {
		result[i] = make([]int, m2Cols)
	}

	var wg sync.WaitGroup

	wg.Add(m1Rows)

	for i := 0; i < m1Rows; i++ {
		go func(row int) {
			defer wg.Done()
			for j := 0; j < m2Cols; j++ {
				sum := 0
				for k := 0; k < m1Cols; k++ {
					sum += m1[row][k] * m2[k][j]
				}
				result[row][j] = sum
			}
		}(i)
	}

	wg.Wait()

	return result
}

func printMatrix(name string, m Matrix) {
	fmt.Println(name + ":")
	for _, row := range m {
		fmt.Println(row)
	}
	fmt.Println("___________________________________")
}

func main() {
	a := Matrix{
		{1, 2, 3, 4},
		{5, 6, 7, 8},
		{9, 10, 11, 12},
	}

	b := Matrix{
		{1, 2},
		{3, 4},
		{5, 6},
		{7, 8},
	}

	printMatrix("Matrix A", a)
	printMatrix("Matrix B", b)
	result := MultiplyMatrix(a, b)
	printMatrix("Result of A x B", result)
}
