func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
    p1, p2 := 0, 0
    length := len(nums1) + len(nums2)

    var mid, midprev int

    for i := 0; i <= length/2; i++ {
        midprev = mid

        if p1 >= len(nums1) {
            mid = nums2[p2]
            p2++
        } else if p2 >= len(nums2) || nums1[p1] < nums2[p2] {
            mid = nums1[p1]
            p1++
        } else {
            mid = nums2[p2]
            p2++
        }
    }

    if length%2 == 0 {
        return float64(mid+midprev) / 2
    }

    return float64(mid)
}