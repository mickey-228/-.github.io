package main
 import "fmt"
func main()  {
//先声明
var name string
//再赋值
name="惠惠"

//声明并赋值
var name1 string="惠惠"
fmt.Println(name1)

//省略类型
var name2 = "惠惠"
fmt.Println(name2)

//声明并赋值 短声明符号
name3:="惠惠"
fmt.Println(name3)

fmt.Println("请输入你的名字：")
fmt.Scanln(&name)
fmt.Println("你的名字是：", name)

fmt.Printf("你的年龄是：")
var age int
n,err:=fmt.Scan(&age)
fmt.Println(n,err,age)
}