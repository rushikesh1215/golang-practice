package main

import "fmt"

// func main() {
// 	fmt.Println("hello world")

	// var name string = "golang"

	
	// var name = "golang"
	// var isAdult bool = true

	// var age int = 30
	// name := "golang"

	// var name string
	// name = "golang"

	// var price float32 = 50.5
	// var price = 50.5
	// price := 50.5

	// fmt.Println(price)

	// const name = "golang"
	// const age = 30

	// fmt.Println(age)

	// const (
	// 	port = 5000
	// 	host = "localhost"
	// )

	// fmt.Println(port, host)

	// while loop
	// i := 1
	// for i <= 3 {
	// 	fmt.Println(i)
	// 	i = i + 1
	// }

	// infinite loop
	// for {
	// 	println("1")
	// }

	// classic for loop
	// for i := 0; i <= 3; i++ {
	// 	// break

	// 	// if i == 2 {
	// 	// 	continue
	// 	// }
	// 	// fmt.Println(i)

	// }

	// for i := range 11 {
	// 	fmt.Println(i)
	// }


	// var nums [4]int

	// nums[0] = 1
	// fmt.Println(nums[0])
	// fmt.Println(nums)
	// array length
	// fmt.Println(len(nums))

	// var vals [4]bool
	// vals[2] = true
	// fmt.Println(vals)

	// var name [3]string
	// name[0] = "golang"
	// fmt.Println(name)

	// to declare it in single line
	// nums := [3]int{1, 2, 3}
	// fmt.Println(nums)

	// 2d arrays
	// nums := [2][2]int{{3, 4}, {5, 6}}
	// fmt.Println(nums)

	// - fixed size, that is predictable
	// - Memory optimazation
	// - Contant time access



	// uninitialized slice is nil
	// var nums []int
	// fmt.Println(nums == nil)
	// fmt.Println(len(nums))

	// var nums = make([]int, 0, 5)
	// capacity -> maximum numbers of elements can fit
	// fmt.Println(cap(nums))
	// fmt.Println(nums == nil)

	// nums := []int{}

	// nums = append(nums, 1)
	// nums = append(nums, 2)

	// nums[0] = 3
	// nums[1] = 5
	// fmt.Println(nums)
	// fmt.Println(cap(nums))
	// fmt.Println(len(nums))

	// var nums = make([]int, 0, 5)
	// nums = append(nums, 2)
	// var nums2 = make([]int, len(nums))

	// // copy function
	// copy(nums2, nums)
	// fmt.Println(nums, nums2)

	// slice operator

	// var nums = []int{1, 2, 3, 4, 5}
	// fmt.Println(nums[0:1])
	// fmt.Println(nums[:2])
	// fmt.Println(nums[1:])

	// slices
	// var nums1 = []int{1, 2, 3}
	// var nums2 = []int{1, 2, 4}

	// fmt.Println(slices.Equal(nums1, nums2))

	// var nums = [][]int{{1, 2, 3}, {4, 5, 6}}
	// fmt.Println(nums)




	// m := make(map[string]string)

	// setting an element
	// m["name"] = "golang"
	// m["area"] = "backend"

	// get an element
	// fmt.Println(m["name"], m["area"])
	// IMP: if key does not exists in the map then it returns zero value

	// m := make(map[string]int)
	// m["age"] = 30
	// m["price"] = 50
	// fmt.Println(m["phone"])
	// fmt.Println(len(m))

	// delete(m, "price")
	// clear(m)

	// fmt.Println(m)
	// fmt.Println(m)

	// m := map[string]int{"price": 40, "phones": 3}

	// v, ok := m["phones"]
	// fmt.Println(v)
	// if ok {
	// 	fmt.Println("all ok")
	// } else {
	// 	fmt.Println("not ok")
	// }

	// m1 := map[string]int{"price": 40, "phones": 3}
	// m2 := map[string]int{"price": 40, "phones": 8}
	// fmt.Println(maps.Equal(m1, m2))





	// nums := []int{6, 7, 8}

	// for i, num := range nums {
	// 	fmt.Println(num, i)
	// }

	// m := map[string]string{"fname": "john", "lname": "doe"}

	// for k, v := range m {
	// 	fmt.Println(k, v)
	// 	fmt.Println(k, v)
	// }

	// for k := range m {
	// 	fmt.Println(k)
	// }

	
	// 300 -> 1 byte , 2 byte
	// for i, c := range "golang" {
	// 	fmt.Println(i, string(c))
	// }

// }

