package main

import (
	"math/rand"
	"sort"
	"testing"
)


func rujukan(a []float64, lo, hi float64) (int, int) {
	kiri := sort.SearchFloat64s(a, lo)
	kanan := sort.Search(len(a), func(i int) bool { return a[i] > hi })
	return kiri, kanan
}

func TestBinarySearchSamaDenganRujukan(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 3000; i++ {
		a := make([]float64, rng.Intn(60)) 
		for j := range a {
			a[j] = float64(rng.Intn(10)) / 2 
		}
		sort.Float64s(a)
		lo := float64(rng.Intn(14)-2) / 2
		hi := lo + float64(rng.Intn(8))/2

		wantL, wantR := rujukan(a, lo, hi)
		iterL, iterR := RangeIter(a, lo, hi)
		recL, recR := RangeRec(a, lo, hi)

		if iterL != wantL || iterR != wantR {
			t.Fatalf("iteratif salah: a=%v [%v,%v] harus (%d,%d) dapat (%d,%d)", a, lo, hi, wantL, wantR, iterL, iterR)
		}
		if recL != wantL || recR != wantR {
			t.Fatalf("rekursif salah: a=%v [%v,%v] harus (%d,%d) dapat (%d,%d)", a, lo, hi, wantL, wantR, recL, recR)
		}
		if RangeLinear(a, lo, hi) != wantR-wantL {
			t.Fatalf("linear salah: a=%v [%v,%v]", a, lo, hi)
		}
	}
}

func TestMergeSort(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	for n := 1; n <= 200; n++ {
		a := make([]float64, n)
		for j := range a {
			a[j] = rng.Float64() * 10
		}
		want := make([]float64, n)
		copy(want, a)
		sort.Float64s(want)

		got := mergeSort(a)
		for j := range want {
			if got[j] != want[j] {
				t.Fatalf("mergeSort salah untuk n=%d", n)
			}
		}
	}
}