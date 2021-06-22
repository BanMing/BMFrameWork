// Package test_code
// @Author:BanMing 
// @Date  :6/21/2021 11:18 PM

package main

import (
	"encoding/binary"
	"fmt"
)

func main() {

}

func endianTest() {
	data := make([]byte, 20)
	binary.LittleEndian.PutUint32(data, uint32(2))
	binary.LittleEndian.PutUint32(data[4:], uint32(3))
	copy(data[8:], "hello")
	fmt.Println("little :", data)

	data1 := make([]byte, 20)
	binary.BigEndian.PutUint32(data1, uint32(3))
	binary.BigEndian.PutUint32(data1[4:], uint32(52))
	copy(data1[8:], "hello")
	fmt.Println("big :", data1)

	fmt.Println(binary.BigEndian.Uint32(data1))
	fmt.Println(binary.BigEndian.Uint32(data1[4:]))
	fmt.Println(string(data1[8:]))

	fmt.Println(binary.LittleEndian.Uint32(data))
	fmt.Println(binary.LittleEndian.Uint32(data[4:]))
	fmt.Println(string(data[8:]))
}
