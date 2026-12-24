package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

var pembaca = bufio.NewReader(os.Stdin)

var hasilTerakhir []Result

func tanya(pesan string) string {
	fmt.Print(pesan)
	teks, _ := pembaca.ReadString('\n')
	return strings.TrimSpace(teks)
}

func tanyaFloat(pesan string, bawaan float64) float64 {
	teks := tanya(pesan)
	if teks == "" {
		return bawaan
	}
	nilai, err := strconv.ParseFloat(strings.Replace(teks, ",", ".", 1), 64)
	if err != nil {
		fmt.Println("Input tidak valid. Menggunakan nilai bawaan.")
		return bawaan
	}
	return nilai
}

func pilihAlgoritma() (bool, bool) {
	fmt.Println("Pilih algoritma:")
	fmt.Println(" 1. Iteratif")
	fmt.Println(" 2. Rekursif")
	fmt.Println(" 3. Keduanya")
	pilihan := tanya("Masukkan pilihan (1/2/3): ")
	switch pilihan {
	case "1":
		return true, false
	case "2":
		return false, true
	case "3":
		return true, true
	default:
		fmt.Println("Pilihan tidak valid.")
		return pilihAlgoritma()
	}
}

func menuCari(sorted []float64) {
	iter, rek := pilihAlgoritma()
	phMin := tanyaFloat("pH Minimum [5.5]: ", 5.5)
	phMax := tanyaFloat("pH Maksimum [6.5]: ", 6.5)
	if phMin > phMax {
		phMin, phMax = phMax, phMin
	}

	fmt.Printf(("\nRentang pH[%.2f, %.2f] pada %d data:\n"), phMin, phMax, len(sorted))
	if iter {
		tampilkanHasil("Iteratif", sorted, phMin, phMax, RangeIter)
	}
	if rek {
		tampilkanHasil("Rekursif", sorted, phMin, phMax, RangeRec)
	}
	fmt.Println(" Cek linear (pembanding):", RangeLinear(sorted, phMin, phMax), "sampel")
}

func tampilkanHasil(nama string, a []float64, lo, hi float64, cari func([]float64, float64, float64) (int, int)) {
	const ulang = 100000
	var kiri, kanan int
	mulai := time.Now()
	for i := 0; i < ulang; i++ {
		kiri, kanan = cari(a, lo, hi)
	}
	rata := float64(time.Since(mulai).Nanoseconds()) / ulang

	fmt.Printf(" %-9s -> indeks [%d, %d] | %d sampel | %s per pencarian\n", nama, kiri, kanan, kanan-kiri, fmtNs(rata))
	for i := kiri; i < kanan && i < kiri+5; i++{
		fmt.Printf("      #%d  pH = %.3f\n", i, a[i])
	}
	if kanan-kiri > 5 {
		fmt.Printf("      ... dan %d sampel lainnya\n", kanan-kiri-5)
	}
}

func bacaUkuran(teks string) []int {
	var hasil []int
	for _, bagian := range strings.Split(teks, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(bagian))
		if err == nil && n > 0 && n <= 2000000 {
			hasil = append(hasil, n)
		}
	}
	if len(hasil) == 0 {
		return []int{1000, 10000, 100000, 500000, 1000000}
	}
	sort.Ints(hasil)
	return hasil
}

func menuBenchmark(data []float64) {
	iter, rek := pilihAlgoritma()
	fmt.Println("\nMasukkan ukuran input n, dipisah koma (maks 2000000).")
	fmt.Println("Contoh: 1000,10000,100000   (kosong = ukuran bawaan)")
	ukuran := bacaUkuran(tanya("Ukuran n: "))
	linear := strings.ToLower(tanya("Sertakan linear scan sebagai pembanding? (y/n) [y]: ")) != "n"

	fmt.Println("\nMengukur... mohon tunggu.")
	hasilTerakhir = RunBenchmark(data, ukuran, iter, rek, linear, 60*time.Millisecond, nil)
	PrintTable(hasilTerakhir)
	CetakGrafikASCII(hasilTerakhir)
}

func menuEkspor() {
	if hasilTerakhir == nil {
		fmt.Println("Belum ada hasil benchmark. Jalankan menu 2 dulu.")
		return
	}
	err := EksporHTML(hasilTerakhir, "hasil_benchmark.html", "hasil_benchmark.csv")
	if err != nil {
		fmt.Println("Gagal ekspor:", err)
		return
	}
	fmt.Println("Tersimpan: hasil_benchmark.html (buka di browser) dan hasil_benchmark.csv")
}

func jalankanMenu(data, sorted []float64) {
	for {
		fmt.Println("\n==========================================")
		fmt.Println("  PENCARIAN RENTANG pH - BINARY SEARCH")
		fmt.Println("  Iteratif vs Rekursif")
		fmt.Println("==========================================")
		fmt.Printf("  Dataset: %d data | pH %.2f - %.2f\n", len(sorted), sorted[0], sorted[len(sorted)-1])
		fmt.Println("\n  1. Cari sampel pada rentang pH")
		fmt.Println("  2. Benchmark running time (tabel)")
		fmt.Println("  3. Ekspor hasil terakhir (grafik HTML dan CSV)")
		fmt.Println("  0. Keluar")

		switch tanya("\nPilihan: ") {
		case "1":
			menuCari(sorted)
		case "2":
			menuBenchmark(data)
		case "3":
			menuEkspor()
		case "0":
			fmt.Println("Sampai jumpa!")
			return
		default:
			fmt.Println("Pilihan tidak dikenal.")
		}
	}
}