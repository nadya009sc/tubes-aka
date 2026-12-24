package main

import "fmt"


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

	jalankanMenu(data, sorted)
}
