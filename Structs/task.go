package main

import (
	"fmt"
)

type Task struct {
	Title string
	Done  bool
}

func (t *Task) MarkDone() {
	t.Done = true
}

func (t Task) CheckStatus() string {
	if t.Done{
		return fmt.Sprint("[x] ", t.Title )
	}
	return fmt.Sprint("[ ] ", t.Title)
}

func main() {
	Task1 := Task{Title: "Pull for tsaritsa in 7.3"}
	Task2:= Task{Title: "Complete Lesson 4"}
	
	tasks := []Task{Task1,Task2}

	tasks[1].MarkDone()

	for _,vals := range tasks{
		fmt.Println(vals.CheckStatus())
	}

}