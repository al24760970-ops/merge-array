package main

import "fmt"

func combinar(a []int, b []int) []int {
	return append(a, b...)
}

func main() {

	n1 := []int{1, 4, 8}
	n2 := []int{6, 2, 0}

	res := combinar(n1, n2)

	fmt.Println(res)
}
