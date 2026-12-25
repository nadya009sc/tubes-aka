package main

import (
	"fmt"
	"os"
)

func main() {
	// membaca dataset
	data, err := loadPH("dataset/Crop_recommendation.csv")

	if err != nil {
		fmt.Println("Gagal membaca dataset:", err)
		return
	}

	fmt.Println("Jumlah data:", len(data))

	sorted := mergeSort(data)

	if len(os.Args) > 1 && os.Args[1] == "web" {
		if err := StartServer(data, sorted, ":8080"); err != nil {
			fmt.Println("Server berhenti:", err)
		}
		return
	}

	jalankanMenu(data, sorted)
}
