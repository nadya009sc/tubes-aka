package main

func lowerBoundRecursive(A []float64, target float64, low int, high int) int {
    if low >= high {
        return low
    }

    mid := (low + high) / 2

    if A[mid] < target {
        return lowerBoundRecursive(A, target, mid+1, high)
    }

    return lowerBoundRecursive(A, target, low, mid)
}

func upperBoundRecursive(A []float64, target float64, low int, high int) int {
    if low >= high {
        return low
    }

    mid := (low + high) / 2

    if A[mid] <= target {
        return upperBoundRecursive(A, target, mid+1, high)
    }

    return upperBoundRecursive(A, target, low, mid)
}