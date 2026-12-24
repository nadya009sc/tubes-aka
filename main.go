package main

import (
	"fmt"
	"time"
)

func main() {
	// membaca dataset
	data, err := loadPH("dataset/Crop_recommendation.csv")

	if err != nil {
		fmt.Println("Gagal membaca dataset:", err)
		return
	}

	fmt.Println("Jumlah data:", len(data))

	// mengurutkan data menggunakan merge sort
	sorted := mergeSort(data)

	fmt.Println("\nData berhasil diurutkan!")

	// rentang pH yang dicari
	targetMin := 5.5
	targetMax := 6.5

	// binary search iteratif
	lowerIter := lowerBoundIterative(sorted, targetMin)
	upperIter := upperBoundIterative(sorted, targetMax)

	fmt.Println("\n=== Binary Search Iteratif ===")
	fmt.Println("Lower Bound:", lowerIter)
	fmt.Println("Upper Bound:", upperIter)
	fmt.Println("Jumlah hasil:", upperIter-lowerIter)

	// binary search rekursif
	lowerRec := lowerBoundRecursive(sorted, targetMin, 0, len(sorted))
	upperRec := upperBoundRecursive(sorted, targetMax, 0, len(sorted))

	fmt.Println("\n=== Binary Search Rekursif ===")
	fmt.Println("Lower Bound:", lowerRec)
	fmt.Println("Upper Bound:", upperRec)
	fmt.Println("Jumlah hasil:", upperRec-lowerRec)

	// ===== TAMBAHAN ORANG 2: benchmark + tabel =====
	fmt.Println("\n=== Benchmark Running Time ===")
	sizes := []int{1000, 10000, 100000, 500000, 1000000}
	hasil := RunBenchmark(data, sizes, true, true, true, 60*time.Millisecond, nil)
	PrintTable(hasil)
}
