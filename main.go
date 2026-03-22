package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/go-note/note"
	"example.com/go-note/todo"
)

type saver interface{
	Save() error
}
// type displayer interface{
// 	Display()
// }
type outputtable interface{
	saver
	Display()
}
// type outputtable interface{
// 	Save() error
// 	Display()
// }

func main(){
title, content := getNoteData()
todoText := getUserInput("Todo text: ")

todo, err := todo.New(todoText)
if err != nil{
	fmt.Println(err)
	return
}
userNote, err := note.New(title,content)
if err != nil{
	fmt.Println(err)
	return
}

err = outputData(todo)
if err != nil{
	return
}


err = outputData(userNote)
}
// // any
// func printSomething(value interface{}){
// 	intVal, ok := value.(int)
// 	if ok {
// 			fmt.Println("integer:", intVal)
// 			return
// 	}
// 	floatVal, ok := value.(float64)
// 	if ok {
// 			fmt.Println("float:", floatVal)
// 			return
// 	}
// 	stringVal, ok := value.(string)
// 	if ok {
// 			fmt.Println("string:", stringVal)
// 			return
// 	}
// 	// switch value.(type){
// 	// case int:
// 	// 	fmt.Println("integer:", value)
// 	// case float64:
// 	// 	fmt.Println("float64", value)
// 	// case string:
// 	// 	fmt.Println(value)
// 	// default:
// 	// }
// }

func outputData(data outputtable) error{
	data.Display()
	return saveData(data) 
}

func saveData(data saver) error{
	err := data.Save()

	if err != nil{
		fmt.Println("Saving the note failed.")
		return err
	}

	fmt.Println("saving the note succeeded!")
	return nil
}

func getNoteData()(string, string){
title:= getUserInput("Note Title:")
content:= getUserInput("Note Content:")
return  title, content
}

func getUserInput(prompt string)(string){
	fmt.Printf("%v ",prompt)
	reader := bufio.NewReader(os.Stdin)
	text, err := reader.ReadString('\n')
	if err != nil{
		return ""
	}
	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text
}