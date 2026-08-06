package main

import (
	"fmt"
	"strings"
	"crypto/sha256"
	"encoding/hex"
)

func getType(v any) string { 
	return fmt.Sprintf("%T", v)
}

// showType prints element's type using getType. It is more convinient
func showType(v ...any){
	for _, e := range v {
		fmt.Println(e, getType(e))
	}	
}

func buildStr(v ...any) string {
	var res strings.Builder 
	for _, e := range v {
		fmt.Fprint(&res, e)
	}
	return res.String()
}

func hasher(target []rune, salt string) string {
	salted := make([]rune, 0, len(target)+len(salt))
	
	salted = append(salted, target[:len(target)/2]...)
	salted = append(salted, []rune(salt)...)
	salted = append(salted, target[len(target)/2:]...)
	
	hash := sha256.Sum256([]byte(string(salted)))
	return hex.EncodeToString(hash[:])
}

func main() {
	var numDecimal int = 42          
	var numOctal int = 052           
	var numHexadecimal int = 0x2A    
	var pi float64 = 3.14            
	var name string = "Golang"       
	var isActive bool = true         
	var complexNum complex64 = 1 + 2i

	showType(numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum)
	
	str := buildStr(numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum)
	fmt.Println(str)
	
	r := []rune(str)
	fmt.Println(r)

	hashed := hasher(r, "go-2024")
	fmt.Println(hashed)
}