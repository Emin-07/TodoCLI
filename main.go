package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"time"
)

const filePath = "./data.csv"

type Data struct {
	Owner string
	Task  string
	Date  string
}

func WriteBase() {
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	headers := []string{"Owner", "Task", "Date"}
	writer := csv.NewWriter(file)
	defer writer.Flush()
	if err := writer.Write(headers); err != nil {
		panic(err)
	}
}

func NewData(owner, task, date string) *Data {
	if owner == "" {
		owner = "admin"
	}
	if task == "" {
		task = "nil"
	}
	if date == "" {
		date = (time.Now()).UTC().Format(time.RFC3339)
	}
	return &Data{
		Owner: owner,
		Task:  task,
		Date:  date,
	}
}

func writeData(data *Data) {
	file, err := os.OpenFile(filePath, os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	defer writer.Flush()

	dataCsv := []string{data.Owner, data.Task, data.Date}
	if err := writer.Write(dataCsv); err != nil {
		panic(err)
	}
}

func getTasks(name string) {
	file, err := os.Open(filePath)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	data, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}
	// writer := tabwriter.NewWriter(os.Stdout, 0, 2, 4, ' ', 0)
	for slice := range data {
		if data[slice][0] == name {
			fmt.Printf("%v\t%v\t%v\n", data[slice][0], data[slice][1], data[slice][2])
		}
	}
}

func getName() string {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("What is your name: ")
	owner, err := reader.ReadString('\n')
	owner = strings.TrimSuffix(owner, "\n")
	owner = strings.TrimSuffix(owner, "\r")
	if err != nil {
		panic(err)
	}

	return owner
}

func getUserData() []string {
	reader := bufio.NewReader(os.Stdin)

	owner := getName()
	fmt.Print("What is your task: ")
	task, err := reader.ReadString('\n')
	task = strings.TrimSuffix(task, "\n")
	task = strings.TrimSuffix(task, "\r")
	if err != nil {
		panic(err)
	}
	fmt.Print("What is the date of yout task: ")
	date, err := reader.ReadString('\n')
	date = strings.TrimSuffix(date, "\n")
	date = strings.TrimSuffix(date, "\r")
	if err != nil {
		panic(err)
	}
	return []string{owner, task, date}
}

func deleteTask(name string) {
	file, err := os.OpenFile(filePath, os.O_RDWR, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	data, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}
	var count, userTaskCount int
	tasksId := make(map[int]int)
	for i := range data {
		count++
		if data[i][0] == name {
			userTaskCount++
			tasksId[userTaskCount] = count
			fmt.Printf("%v) %v\t%v\t%v\n", userTaskCount, data[i][0], data[i][1], data[i][2])
		}
	}

	var taskToDelete int
	fmt.Print("Which task do you want to delete: ")
	fmt.Scan(&taskToDelete)

	var tasks [][]string

	if taskToDelete > userTaskCount || taskToDelete < 0 {
		myError := fmt.Errorf("Task with id %v doesn't exist, id should be between %v-%v", taskToDelete, 0, userTaskCount)
		panic(myError)
	}

	for i := range data {
		if i+1 != tasksId[taskToDelete] {
			tasks = append(tasks, data[i])
		}
	}
	fixedFile, err := os.Create(filePath)
	if err != nil {
		panic(err)
	}

	writer := csv.NewWriter(fixedFile)
	defer writer.Flush()
	writer.WriteAll(tasks)

}

func updateTask(name string) {
	file, err := os.OpenFile(filePath, os.O_RDWR, 0644)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	data, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}
	var count, userTaskCount int
	tasksId := make(map[int]int)
	for i := range data {
		count++
		if data[i][0] == name {
			userTaskCount++
			tasksId[userTaskCount] = count
			fmt.Printf("%v) %v\t%v\t%v\n", userTaskCount, data[i][0], data[i][1], data[i][2])
		}
	}

	var taskToChange int
	fmt.Print("Which task do you want to update: ")
	fmt.Scan(&taskToChange)

	var tasks [][]string

	if taskToChange > userTaskCount || taskToChange < 0 {
		myError := fmt.Errorf("Task with id %v doesn't exist, id should be between %v-%v", taskToChange, 0, userTaskCount)
		panic(myError)
	}

	changeData := getUserData()

	for i := range data {
		if i+1 == tasksId[taskToChange] {
			if changeData[0] != "" {
				data[i][0] = changeData[0]
			}
			if changeData[1] != "" {
				data[i][1] = changeData[1]
			}
			if changeData[2] != "" {
				data[i][2] = changeData[2]
			}
		}
		tasks = append(tasks, data[i])
	}
	fixedFile, err := os.Create(filePath)
	if err != nil {
		panic(err)
	}

	writer := csv.NewWriter(fixedFile)
	writer.WriteAll(tasks)
}

func main() {
	for {
		var keepOn int
		fmt.Println("Do you want to interact with data? \n0)No\t 1)Yes ")
		fmt.Scan(&keepOn)
		if keepOn == 1 {
			var whichAction int
			fmt.Println("What action do you want to do:\n1)\tCreate \n2)\tRead \n3)\tUpdate \n4)\tDelete")
			fmt.Scan(&whichAction)
			WriteBase()
			switch whichAction {
			case 1:
				data := getUserData()
				writingData := NewData(data[0], data[1], data[2])
				writeData(writingData)
			case 2:
				name := getName()
				getTasks(name)
			case 3:
				name := getName()
				updateTask(name)
			case 4:
				name := getName()
				deleteTask(name)
			default:
				break
			}

		} else {
			break
		}

	}
}
