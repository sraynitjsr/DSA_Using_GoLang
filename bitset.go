package main

import (
	"fmt"
	"math/bits"
)

type BitSet struct {
	data []uint64
	size uint
}

func NewBitSet(size uint) *BitSet {
	return &BitSet{
		data: make([]uint64, (size+63)/64),
		size: size,
	}
}

func (b *BitSet) check(i uint) {
	if i >= b.size {
		panic("bitset: index out of range")
	}
}

func (b *BitSet) Set(i uint) {
	b.check(i)
	b.data[i/64] |= uint64(1) << (i % 64)
}

func (b *BitSet) Clear(i uint) {
	b.check(i)
	b.data[i/64] &^= uint64(1) << (i % 64)
}

func (b *BitSet) Flip(i uint) {
	b.check(i)
	b.data[i/64] ^= uint64(1) << (i % 64)
}

func (b *BitSet) Get(i uint) bool {
	b.check(i)
	return b.data[i/64]&(uint64(1)<<(i%64)) != 0
}

func (b *BitSet) SetAll() {
	for i := range b.data {
		b.data[i] = ^uint64(0)
	}
	b.maskUnusedBits()
}

func (b *BitSet) ClearAll() {
	clear(b.data)
}

func (b *BitSet) FlipAll() {
	for i := range b.data {
		b.data[i] = ^b.data[i]
	}
	b.maskUnusedBits()
}

func (b *BitSet) maskUnusedBits() {
	if b.size == 0 || b.size%64 == 0 {
		return
	}
	b.data[len(b.data)-1] &= (uint64(1) << (b.size % 64)) - 1
}

func (b *BitSet) Count() int {
	count := 0
	for _, word := range b.data {
		count += bits.OnesCount64(word)
	}
	return count
}

func (b *BitSet) Any() bool {
	for _, word := range b.data {
		if word != 0 {
			return true
		}
	}
	return false
}

func (b *BitSet) All() bool {
	for i := uint(0); i < b.size; i++ {
		if !b.Get(i) {
			return false
		}
	}
	return true
}

func (b *BitSet) compatible(other *BitSet) {
	if other == nil || b.size != other.size {
		panic("bitset: incompatible sizes")
	}
}

func (b *BitSet) And(other *BitSet) {
	b.compatible(other)
	for i := range b.data {
		b.data[i] &= other.data[i]
	}
}

func (b *BitSet) Or(other *BitSet) {
	b.compatible(other)
	for i := range b.data {
		b.data[i] |= other.data[i]
	}
}

func (b *BitSet) Xor(other *BitSet) {
	b.compatible(other)
	for i := range b.data {
		b.data[i] ^= other.data[i]
	}
}

func (b *BitSet) AndNot(other *BitSet) {
	b.compatible(other)
	for i := range b.data {
		b.data[i] &^= other.data[i]
	}
}

func (b *BitSet) FirstSet() int {
	for i, word := range b.data {
		if word != 0 {
			return i*64 + bits.TrailingZeros64(word)
		}
	}
	return -1
}

func (b *BitSet) NextSet(index uint) int {
	if index >= b.size {
		return -1
	}

	wordIndex := index / 64
	word := b.data[wordIndex] & (^uint64(0) << (index % 64))

	for {
		if word != 0 {
			result := int(wordIndex*64) + bits.TrailingZeros64(word)
			if uint(result) < b.size {
				return result
			}
			return -1
		}

		wordIndex++
		if wordIndex >= uint(len(b.data)) {
			return -1
		}
		word = b.data[wordIndex]
	}
}

func (b *BitSet) String() string {
	result := make([]byte, b.size)

	for i := uint(0); i < b.size; i++ {
		result[i] = '0'
		if b.Get(i) {
			result[i] = '1'
		}
	}
	return string(result)
}

func main() {
	b := NewBitSet(128)

	b.Set(0)
	b.Set(5)
	b.Set(63)
	b.Set(64)
	b.Set(100)

	fmt.Println("BitSet:", b)
	fmt.Println("Count:", b.Count())
	fmt.Println("Get(5):", b.Get(5))
	fmt.Println("FirstSet:", b.FirstSet())
	fmt.Println("NextSet(6):", b.NextSet(6))

	b.Flip(5)
	fmt.Println("After Flip:", b)

	b.Clear(63)
	fmt.Println("After Clear:", b)

	b.SetAll()
	fmt.Println("After SetAll:", b.Count())

	b.ClearAll()
	fmt.Println("After ClearAll:", b.Count())
}
