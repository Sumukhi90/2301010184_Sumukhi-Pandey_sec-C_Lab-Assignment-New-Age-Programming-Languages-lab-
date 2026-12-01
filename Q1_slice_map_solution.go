package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)
	a := make([]int, n)
	counts := make(map[int]int)
	for i := range a {
		fmt.Scan(&a[i])
		counts[a[i]]++
	}
	fmt.Println("Slice:", a)
	if n > 0 {
		min, max := a[0], a[0]
		for _, x := range a[1:] {
			if x < min { min = x }
			if x > max { max = x }
		}
		fmt.Println("Largest:", max, "Smallest:", min)
	}
	for x, count := range counts {
		fmt.Println(x, count)
	}
	var i int
	fmt.Scan(&i)
	if i < 0 || i >= len(a) {
		fmt.Println("Invalid index")
	} else {
		a = append(a[:i], a[i+1:]...)
	}
	fmt.Println("Updated slice:", a)
}
