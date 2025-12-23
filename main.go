package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

type TaskModel struct {
	Id          int       `json:"id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type TaskRecords struct {
	Tasks []TaskModel `json:"tasks"`
}

const fileName = "tasks.json"

func main() {
	dataStore, err := loadData(fileName)

	if err != nil {
		log.Fatalf("Error loading data: %v", err)
	}

	rootCmd := &cobra.Command{
		Use:   "task-cli",
		Short: "Task cli is friendly command line application",
		Long:  "Task cli is friendly command line application to manage your tasks",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Hello, Welcome to Task CLI Application .......!!")
		},
	}

	addCmd := &cobra.Command{
		Use:   "add",
		Short: "Adding a new task",
		Long:  "Add a new task to your task list",
		Run: func(cmd *cobra.Command, args []string) {
			addTask(dataStore, strings.TrimSpace(args[0]))
		},
	}

	updateCmd := &cobra.Command{
		Use:   "update",
		Short: "Update an existing task",
		Long:  "Update the description of an existing task by its ID",
		Run: func(cmd *cobra.Command, args []string) {
			var targetId int
			fmt.Sscanf(args[0], "%d", &targetId)
			newDescription := strings.TrimSpace(args[1])
			updateData(targetId, &newDescription, nil)
		},
	}

	deleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete an existing task",
		Long:  "Delete an existing task by its ID",
		Run: func(cmd *cobra.Command, args []string) {
			var targetId int
			fmt.Sscanf(args[0], "%d", &targetId)
			deleteData(targetId)
		},
	}

	markInProgressCmd := &cobra.Command{
		Use:   "mark-in-progress",
		Short: "Mark a task as in progress",
		Long:  "Mark an existing task as in progress by its ID",
		Run: func(cmd *cobra.Command, args []string) {
			var targetId int
			fmt.Sscanf(args[0], "%d", &targetId)
			status := "in-progress"
			updateData(targetId, nil, &status)
		},
	}

	markDoneCmd := &cobra.Command{
		Use:   "mark-done",
		Short: "Mark a task as done",
		Long:  "Mark an existing task as done by its ID",
		Run: func(cmd *cobra.Command, args []string) {
			var targetId int
			fmt.Sscanf(args[0], "%d", &targetId)
			status := "done"
			updateData(targetId, nil, &status)
		},
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all tasks",
		Long:  "List all tasks with optional status filtering",
		Run: func(cmd *cobra.Command, args []string) {
			status := ""
			if len(args) > 0 {
				status = args[0]
			}
			if status == "" {
				listFilterData(nil)
			} else {
				listFilterData(&status)
			}
		},
	}

	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(markInProgressCmd)
	rootCmd.AddCommand(markDoneCmd)
	rootCmd.AddCommand(listCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
	}
}

func listFilterData(status *string) {

	fileData, err := loadData(fileName)
	if err != nil {
		fmt.Println("Error: File not found.")
		return
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.Header([]string{"ID", "Task", "Status", "Created At", "Updated At"})

	for _, task := range fileData.Tasks {
		// Jika status diberikan, filter berdasarkan status
		if status == nil || task.Status == *status {
			table.Append([]string{
				strconv.Itoa(task.Id),
				task.Description,
				task.Status,
				task.CreatedAt.Format(time.RFC3339),
				task.UpdatedAt.Format(time.RFC3339),
			})
		}
	}
	table.Render()
}

func addTask(dataStore TaskRecords, description string) {
	newID := getNextID(dataStore.Tasks)
	newTask := TaskModel{
		Id:          newID,
		Description: description,
		Status:      "todo",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	dataStore.Tasks = append(dataStore.Tasks, newTask)

	err := saveData(dataStore)
	if err != nil {
		log.Fatalf("Error saving data: %v", err)
	}

	fmt.Printf("Task added successfully (ID: %d)", newTask.Id)
}

func saveData(dataStore TaskRecords) error {
	jsonData, err := json.MarshalIndent(dataStore, "", "  ")
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(fileName, jsonData, 0644)
	if err != nil {
		return err
	}

	return nil
}

func updateData(targetId int, newDescription *string, newProgress *string) {

	fileData, err := loadData(fileName)
	if err != nil {
		fmt.Println("Error: File not found.")
		return
	}

	found := false
	for i := range fileData.Tasks {
		if fileData.Tasks[i].Id == targetId {
			errDescription := newDescription
			if errDescription != nil {
				fileData.Tasks[i].Description = *newDescription
			}
			errProgress := newProgress
			if errProgress != nil {
				fileData.Tasks[i].Status = *newProgress
			}
			fileData.Tasks[i].UpdatedAt = time.Now()
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Entry with ID %d not found.\n", targetId)
		return
	}

	err = saveData(fileData)
	if err != nil {
		fmt.Printf("Error saving updated data: %v\n", err)
		return
	}

	fmt.Printf("Task updated successfully (ID: %d)", targetId)
}

func deleteData(targetId int) {

	fileData, err := loadData(fileName)
	if err != nil {
		fmt.Println("Error: File not found.")
		return
	}
	found := false
	for i := range fileData.Tasks {
		if fileData.Tasks[i].Id == targetId {
			fileData.Tasks = append(fileData.Tasks[:i], fileData.Tasks[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		fmt.Printf("Entry with ID %d not found.\n", targetId)
		return
	}
	err = saveData(fileData)
	if err != nil {
		fmt.Printf("Error saving updated data: %v\n", err)
		return
	}
	fmt.Printf("Task deleted successfully (ID: %d)", targetId)
}

func loadData(filename string) (TaskRecords, error) {
	dataStore := TaskRecords{}
	file, err := ioutil.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return dataStore, nil
		}
		return dataStore, err
	}

	err = json.Unmarshal(file, &dataStore)
	if err != nil {
		return dataStore, err
	}

	return dataStore, nil
}

func getNextID(tasks []TaskModel) int {
	maxID := 0
	for _, record := range tasks {
		if record.Id > maxID {
			maxID = record.Id
		}
	}
	return maxID + 1
}
