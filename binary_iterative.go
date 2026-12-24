package main

func lowerBoundIterative(A []float64, target float64) int {
    low := 0
    high := len(A)

    for low < high {
        mid := (low + high) / 2

        if A[mid] < target {
            low = mid + 1
        } else {
            high = mid
        }
    }

    return low
}

func upperBoundIterative(A []float64, target float64) int {
    low := 0
    high := len(A)

    for low < high {
        mid := (low + high) / 2

        if A[mid] <= target {
            low = mid + 1
        } else {
            high = mid
        }
    }

    return low
}