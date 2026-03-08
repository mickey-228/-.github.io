package main

import"fmt"

func main(){
	// var nameList [3]string=[3]string{"凤凤","小王","小李"}
	// fmt.Println(nameList)

	var nameList[] string=[]sring{}
	//var nameList=[]string{}
	nameList1:=make([]string, 0)   
	//nameList=append(nameList,"凤凤")
	fmt.Println(nameList==nil)

	ageList:=make([]int, 3)
	fmt.Println(ageList)

	array:=[3]{1,2,3}
	slices:=array[:]
	fmt.Println(slices)
	fmt.Println(array[0:2])

	var ints=[]int{4,6,7,3}
	sort.Ints(ints)
	fmt.Println(ints)
}