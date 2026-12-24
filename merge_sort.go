package main

func mergeSort(A []float64) []float64 {
    if len(A) <= 1 {
        return A
    }

    mid := len(A) / 2

    left := mergeSort(A[:mid])
    right := mergeSort(A[mid:])

    return merge(left, right)
}

func merge(left, right []float64) []float64 {
    result := []float64{}

    i, j := 0, 0

    for i < len(left) && j < len(right) {
        if left[i] <= right[j] {
            result = append(result, left[i])
            i++
        } else {
            result = append(result, right[j])
            j++
        }
    }

    result = append(result, left[i:]...)
    result = append(result, right[j:]...)

    return result
}