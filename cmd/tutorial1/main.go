package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

func main() {
	/*	var intNum int = 32767
		intNum = intNum + 1
		fmt.Println(intNum)

		var floatNum float64 = 12345678.9
		fmt.Println(floatNum)

		var floatNum32 float32 = 10.1
		var intNum32 int32 = 2
		var result float32 = floatNum32 + float32(intNum32)
		fmt.Println(result)

		var intNum1 int = 3
		var intNum2 int = 2
		fmt.Println(intNum1 / intNum2)
		fmt.Println(intNum1 % intNum2)

		var myString string = "Hello" + " " + "World"
		fmt.Println(myString)

		fmt.Println(utf8.RuneCountInString("γ"))

		var myRune rune = 'a'
		fmt.Println(myRune)

		var myBoolean bool = false
		fmt.Println(myBoolean)

		var intNum3 rune
		fmt.Println(intNum3)

		var myVar string = "text"
		fmt.Println(myVar)

		var1, var2 := 1, 2
		fmt.Println(var1, var2)

		const myConst string = "const value"
		fmt.Println(myConst)

		const pi float32 = 3.1415

		//call function
		printMe()

		var numerator int = 11
		var denominator int = 0
		var resultDiv, remainderDiv, err = intDivision(numerator, denominator)
		if err != nil {
			fmt.Printf(err.Error())
		} else if remainderDiv == 0 {
			fmt.Printf("The result of the integer division is %v", resultDiv)
		} else {
			fmt.Printf("The result of the integer division is %v with remainder %v", resultDiv, remainderDiv)
		}

		//Array
		var intArr [3]int
		intArr[1] = 123
		fmt.Println(intArr[0:2])

		var intSlice []int32 = []int32{4, 5, 6}
		fmt.Println(intSlice)
		fmt.Printf("The lenght is %v with capacity %v", len(intSlice), cap(intSlice))
		intSlice = append(intSlice, 7)
		fmt.Println(intSlice)

		var intSlice2 []int32 = []int32{8, 9}
		intSlice = append(intSlice, intSlice2...)
		fmt.Println(intSlice)

		fmt.Printf("The lenght is %v with capacity %v", len(intSlice), cap(intSlice))

		var myMap map[string]uint8 = make(map[string]uint8)
		fmt.Println(myMap)

		var myMap2 = map[string]uint8{"Adam": 23, "Sarah": 45}
		fmt.Println(myMap2["Adam"])

		var age, ok = myMap2["Jason"]
		if ok {
			fmt.Printf("The age is %v,age", age)
		} else {
			fmt.Println("Invalid name")
		}

		for name, age := range myMap2 {
			fmt.Printf("Index: %v , Value: %v \n", name, age)
		}

		for i, v := range intArr {
			fmt.Printf("Index: %v , Value: %v \n", i, v)
		}
		//speed test
		var n int = 1000000
		var testSlice = []int{}
		var testSlice2 = make([]int, 0, n)
		fmt.Printf("Total time without preallocation: %v\n", timeLoop(testSlice, n))
		fmt.Printf("Total time with preallocation: %v\n", timeLoop(testSlice2, n))

	string_manipulation_expl()*/
	explain_structs_interfaces()
}

type owner struct {
	name string
}

type gasEngine struct {
	mpg     uint8
	gallons uint8
	owner
}

type electricEngine struct {
	mpkwh uint8
	kwh   uint8
}

func (e electricEngine) milesleft() uint8 {
	return e.mpkwh * e.kwh
}

func (e gasEngine) milesleft() uint8 {
	return e.gallons * e.mpg
}

type engine interface {
	milesleft() uint8
}

func canMakeIt(e engine, miles uint8) {
	fmt.Printf("\n Total miles left in tank: %v\n", e.milesleft())
	if miles <= e.milesleft() {
		fmt.Println("You can make it there!")
	} else {
		fmt.Println("Need to fuel up first!")
	}
}

func explain_structs_interfaces() {

	var myEngine gasEngine = gasEngine{25, 15, owner{"John"}}
	var myEngine1 electricEngine = electricEngine{25, 15}
	fmt.Println(myEngine.mpg, myEngine.gallons, myEngine.name)

	canMakeIt(myEngine, 50)
	canMakeIt(myEngine1, 50)
}

func string_manipulation_expl() {
	var myString = []rune("resume")
	var indexed = myString[1]
	fmt.Printf("\n%v , %T\n", indexed, indexed)
	for i, v := range myString {
		fmt.Println(i, v)
	}
	fmt.Printf("\nThe lenght of 'myString' is %v", len(myString))

	var myRune = 'a'
	fmt.Printf("\nmyRune = %v", myRune)

	var strSlice = []string{"s", "u", "b", "s", "c", "r", "i", "b", "e"}
	var catStr = ""
	//slow option of concatenate as memory allocates on iteration due to string creation
	// for i := range strSlice {
	// 	catStr += strSlice[i]
	// }
	// fmt.Printf("\n%v", catStr)

	//fraster option of concatenation
	var strBuilder strings.Builder
	for i := range strSlice {
		strBuilder.WriteString(strSlice[i])
	}
	catStr = strBuilder.String()
	fmt.Printf("\n%v", catStr)
}

func printMe() {
	fmt.Println("Hello world from function.")
}

func intDivision(numerator int, denominator int) (int, int, error) {
	var err error
	if denominator == 0 {
		err = errors.New("Cannot divide by zero")
		return 0, 0, err
	}
	var quotient int = numerator / denominator
	var remainder int = numerator % denominator
	return quotient, remainder, err
}

func timeLoop(slice []int, n int) time.Duration {
	var t0 = time.Now()
	for len(slice) < n {
		slice = append(slice, 1)
	}
	return time.Since(t0)
}
