package main

import "fmt"

func main() {
	bloom := []int{0, 0, 0, 0, 0, 0, 0, 0, 0}
	bloomFilter := BloomFilter{
		M:     10,
		K:     3,
		N:     0,
		Bloom: bloom,
	}

	bloomFilter.Add("mama")

	probablyContains := bloomFilter.Contains("kukuruyuk")

	fmt.Println("the bloom", bloomFilter.Bloom)

	fmt.Println("probably contains", probablyContains)

}