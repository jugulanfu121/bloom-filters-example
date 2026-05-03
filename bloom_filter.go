package main

import (
	"crypto/sha256"
	"fmt"
)

type BloomFilter struct {
	M     int // size of bloom filter (the length of hash)
	K     int // number of hash functions
	N     int // total count of the elements inserted in the set
	Bloom []int
}

func (f *BloomFilter) GetBitArrayIndices(item string) []int {

	var indexList []int
	hash := sha256.New()

	for i := 1; i <= f.K; i ++ {
		hashed, _ := hash.Write([]byte(item))
		val := (hashed + i * hashed) % f.M
		indexList = append(indexList, val)
	}
	return indexList
}

func (f *BloomFilter) Add(item string){
	bitArrayIndices := f.GetBitArrayIndices(item)

	fmt.Println("add indices", bitArrayIndices)

	for _, v := range bitArrayIndices {
		f.Bloom[v] = 1
	}

	f.N += 1
}

func (f *BloomFilter) Contains(item string) bool{
	bitArrayIndices := f.GetBitArrayIndices(item)

	fmt.Println("contain indices", bitArrayIndices)

	for _, v := range bitArrayIndices{
		if f.Bloom[v] != 1 {
			return false
		}
	}

	return true
}