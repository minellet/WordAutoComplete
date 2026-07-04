package main

import (
	"bufio"
	"fmt"
	"strings"
	"os"
)
func compare(part_word string,word string)bool{
	if strings.HasPrefix(word,part_word){return true;}
	return false
}
func closest_dicword(part_word string,scanner *bufio.Scanner)string{
	//finding top3 
	find_count:=0
	ans:=""
	for scanner.Scan(){
		word:=scanner.Text();
		check:=compare(part_word,word);
		if check{
			ans+=" "+word;
			find_count+=1;
		}
		if find_count>2{return ans}

	}
	if ans==""{return "not found";}
	return ans

}

func main() {
	var part_word string;
	fmt.Print("Enter part string:")
	fmt.Scan(&part_word);


	file,err:=os.Open("20k.txt");
	if err !=nil{
		fmt.Println("err");
	}
	defer file.Close();
	
	scanner:=bufio.NewScanner(file)
	word:=closest_dicword(part_word,scanner);
	fmt.Println(word);
}
