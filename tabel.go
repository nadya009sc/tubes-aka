package main

import (
	"fmt"
	"strings"
)

// fmtNs mengubah nanodetik jadi teks yang enak dibaca (ns / µs / ms).
func fmtNs(v float64) string {
	switch {
	case v < 0:
		return "-"
	case v >= 1e6:
		return fmt.Sprintf("%.2f ms", v/1e6)
	case v >= 1e3:
		return fmt.Sprintf("%.2f µs", v/1e3)
	}
	return fmt.Sprintf("%.1f ns", v)
}

// PrintTable mencetak tabel perbandingan running time.
func PrintTable(res []Result) {
	fmt.Println()
	fmt.Printf("%-10s | %-12s | %-12s | %-12s | %-14s\n", "n", "Iteratif", "Rekursif", "Linear", "Rekursif/Iter")
	fmt.Println(strings.Repeat("-", 70))
	for _, r := range res {
		ratio := "-"
		if r.Iter > 0 && r.Rec > 0 {
			ratio = fmt.Sprintf("%.2fx", r.Rec/r.Iter)
		}
		fmt.Printf("%-10d | %-12s | %-12s | %-12s | %-14s\n", r.N, fmtNs(r.Iter), fmtNs(r.Rec), fmtNs(r.Linear), ratio)
	}
	fmt.Println("(waktu = rata-rata per satu pencarian rentang pH)")
}
