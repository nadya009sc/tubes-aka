package main

import (
    "encoding/csv"
    "os"
    "strconv"
    "strings"
)

func loadPH(path string) ([]float64, error) {
    file, err := os.Open(path)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    reader := csv.NewReader(file)

    records, err := reader.ReadAll()
    if err != nil {
        return nil, err
    }

    // membaca nama kolom
    header := records[0]

    phIndex := -1

    for i, column := range header {
        column = strings.TrimPrefix(column, "\ufeff")

        if strings.TrimSpace(column) == "ph" {
            phIndex = i
            break
        }
    }

    if phIndex == -1 {
        return nil, os.ErrNotExist
    }

    // mengambil seluruh nilai pH
    var data []float64

    for _, record := range records[1:] {
        value := strings.TrimSpace(record[phIndex])

        ph, err := strconv.ParseFloat(value, 64)
        if err != nil {
            continue
        }

        data = append(data, ph)
    }

    return data, nil
}