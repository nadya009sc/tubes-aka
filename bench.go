package main

import (
	"math"
	"math/rand"
	"time"
)

// ------------------------------------------------------------
// Pembungkus tipis: menyambungkan fungsi milik Orang 1
// (lowerBoundIterative, dst.) menjadi pencarian rentang [lo, hi].
// Hasil [L, R): sampel ada di indeks L sampai R-1.
// ------------------------------------------------------------

func RangeIter(a []float64, lo, hi float64) (int, int) {
	return lowerBoundIterative(a, lo), upperBoundIterative(a, hi)
}

func RangeRec(a []float64, lo, hi float64) (int, int) {
	return lowerBoundRecursive(a, lo, 0, len(a)), upperBoundRecursive(a, hi, 0, len(a))
}

// RangeLinear = pembanding O(n): scan seluruh baris (bukan binary search).
func RangeLinear(a []float64, lo, hi float64) int {
	c := 0
	for _, v := range a {
		if v >= lo && v <= hi {
			c++
		}
	}
	return c
}

// ------------------------------------------------------------
// Benchmark
// ------------------------------------------------------------

// Result = waktu rata-rata per SATU pencarian rentang (nanodetik).
// Nilai -1 artinya algoritma itu tidak diukur.
type Result struct {
	N      int
	Iter   float64
	Rec    float64
	Linear float64
}

type query struct{ lo, hi float64 }

var sink int // supaya compiler tidak membuang kode yang hasilnya tak dipakai

// Dataset asli hanya 2200 baris. Untuk ukuran lain, data di-resample dari
// pH asli + noise kecil, lalu diurutkan dengan mergeSort (milik Orang 1).
// Proses ini TIDAK ikut diukur.
func expand(base []float64, n int, rng *rand.Rand) []float64 {
	out := make([]float64, n)
	for i := range out {
		v := base[rng.Intn(len(base))] + rng.NormFloat64()*0.05
		out[i] = math.Max(3.5, math.Min(9.94, v))
	}
	return mergeSort(out)
}

func makeQueries(rng *rand.Rand, count int) []query {
	qs := make([]query, count)
	for i := range qs {
		lo := 4.0 + rng.Float64()*5.0
		qs[i] = query{lo, lo + 0.1 + rng.Float64()*1.0}
	}
	return qs
}

// measure mengulang f sampai total waktu >= target, lalu mengembalikan ns/operasi.
// Diulang karena satu pencarian hanya butuh puluhan nanodetik (terlalu kecil
// untuk diukur satu kali).
func measure(f func(q query) int, qs []query, target time.Duration) float64 {
	ops := 0
	start := time.Now()
	for {
		for _, q := range qs {
			sink += f(q)
		}
		ops += len(qs)
		if el := time.Since(start); el >= target {
			return float64(el.Nanoseconds()) / float64(ops)
		}
	}
}

// RunBenchmark: base = data pH asli; sizes = daftar ukuran n.
func RunBenchmark(base []float64, sizes []int, doIter, doRec, doLin bool,
	target time.Duration, progress func(n int)) []Result {

	rng := rand.New(rand.NewSource(42))
	qs := makeQueries(rng, 200)
	var res []Result
	for _, n := range sizes {
		if progress != nil {
			progress(n)
		}
		a := expand(base, n, rng)
		r := Result{N: n, Iter: -1, Rec: -1, Linear: -1}
		if doIter {
			r.Iter = measure(func(q query) int { l, h := RangeIter(a, q.lo, q.hi); return h - l }, qs, target)
		}
		if doRec {
			r.Rec = measure(func(q query) int { l, h := RangeRec(a, q.lo, q.hi); return h - l }, qs, target)
		}
		if doLin {
			r.Linear = measure(func(q query) int { return RangeLinear(a, q.lo, q.hi) }, qs[:20], target)
		}
		res = append(res, r)
	}
	return res
}
