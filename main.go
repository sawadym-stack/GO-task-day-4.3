package main

import "fmt"

func num(n *int){
	*n=50
}

func main(){
	a:=12
    x:=10
	num(&x)
	num(&a)
	fmt.Println(x,a)
}