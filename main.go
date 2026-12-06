package main

import (
	"bufio"
	"fmt"
	"go/types"
	"os"
	"strings"

	"example.com/note/note"
	"example.com/note/todo"
)

type saver interface{
	Save() error
}



type displayer interface{
	Display()
}

type outputabble interface{
	saver
	displayer
	//Display() also works
}

//type outputabble interface{
//	Save() error
//	Display()
//}


func main() {
	//printSomething(1) testing any type function
	//printSomething(1.5)
	//printSomething("Hello")
	
	title, content := getNoteData()
	todoText:= getuserInput("Todo text:")

	todo, err:= todo.New(todoText)

	if err != nil {
		fmt.Println(err)
		return
	}


	userNote, err := note.New(title, content)

	if err != nil {
		fmt.Println(err)
		return
	}

	err = outputData(todo)

	if err != nil {
		return
	}

	err = outputData(userNote)
}

func printSomething(value interface{}){ // any value is allowed
	intVal, ok := value.(int)
	if ok {
		fmt.Println("Integer: ", intVal)
		return
	}

	floatVal, ok := value.(float64)
	if ok {
		fmt.Println("Float: ", floatVal)
		return
	}

	stringVal, ok := value.(string)
	if ok {
		fmt.Println("String: ", stringVal)
		return
	}
	
	// switch value.(type){
	// case int:
	// 	fmt.Println("Integer: ", value)
	// case float64:
	// 	fmt.Println("Float: ", value)
	// case string:
	// 	fmt.Println(value)
	// }
}

func outputData(data outputabble) error {
	data.Display()
	return saveData(data)
}

func getNoteData() (string, string) {
	title := getuserInput("Note title: ")

	content := getuserInput("Note content:")

	return title, content
}

func saveData(data saver) error {
	err := data.Save()

	if err != nil {
		fmt.Println("Saving the data failed!")
		return err
	}

	fmt.Println("Saving the data...")
	return nil
}


func getuserInput(prompt string) string {
	fmt.Printf("%v ", prompt)

	reader := bufio.NewReader(os.Stdin)

	text, err := reader.ReadString('\n')

	if err != nil {
		return ""
	}

	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text
}
