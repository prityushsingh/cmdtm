// old version with all CRUD OPS

// package main

// import (
// 	"fmt"
// 	"os"
// )

// func addTask(arg []string) {
// 	fmt.Println("The command selected is add")
// 	if len(arg) < 3 {
// 		fmt.Println("Please add the work")
// 	} else {
// 		work := arg[2]
// 		fmt.Println("work is :", work)
// 		tasks, err := loadTasks()
// 		if err != nil {
// 			fmt.Println(err)
// 			return
// 		}
// 		fmt.Println(tasks)
// 		id := len(tasks) + 1

// 		newTask := Task{
// 			ID:    id,
// 			Title: work,
// 			Done:  false,
// 		}
// 		tasks = append(tasks, newTask)
// 		err = saveTasks(tasks)
// 		if err != nil {
// 			fmt.Println("error saving tasks:", err)
// 			return
// 		}
// 		// fmt.Println(tasks)
// 		listTasks()
// 	}
// }

// func listTasks() {
// 	fmt.Println("The command selected is list")
// 	tasks, err := loadTasks()
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	for _, value := range tasks {
// 		status := "[ ]"
// 		if value.Done {
// 			status = "[X]"
// 		}
// 		fmt.Println(value.ID, status, ":", value.Title)
// 	}
// }

// func doneTask(arg []string) {
// 	if len(arg) < 3 {
// 		fmt.Println("Please provide task ID")
// 		return
// 	}

// 	idStr := arg[2]

// 	var id int
// 	fmt.Sscanf(idStr, "%d", &id)

// 	tasks, err := loadTasks()
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	found := false

// 	for i := range tasks {
// 		if tasks[i].ID == id {
// 			tasks[i].Done = true
// 			found = true
// 			break
// 		}
// 	}

// 	if !found {
// 		fmt.Println("Task not found")
// 		return
// 	}

// 	err = saveTasks(tasks)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	fmt.Println("Task marked as done")
// }

// func deleteTask(arg []string) {

// 	if len(arg) < 3 {
// 		fmt.Println("Please provide task ID")
// 		return
// 	}

// 	idStr := arg[2]

// 	var id int
// 	fmt.Sscanf(idStr, "%d", &id)

// 	tasks, err := loadTasks()
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	index := -1

// 	for i, task := range tasks {
// 		if task.ID == id {
// 			index = i
// 			break
// 		}
// 	}

// 	if index == -1 {
// 		fmt.Println("Task not found")
// 		return
// 	}

// 	tasks = append(tasks[:index], tasks[index+1:]...)

// 	err = saveTasks(tasks)
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}

// 	fmt.Println("Task deleted successfully")
// }

// func main() {
// 	// fmt.Println("cmdtm running")

// 	arguments := os.Args
// 	if len(arguments) < 2 {
// 		fmt.Println("Please provide a command")
// 	} else {
// 		commands := arguments[1]

// 		switch commands {

// 		case "add":
// 			addTask(arguments)
// 		case "list":
// 			listTasks()
// 		case "delete":
// 			deleteTask(arguments)
// 		case "done":
// 			doneTask(arguments)
// 		default:
// 			fmt.Println("Unknown command")
// 		}
// 	}
// }

// New version with Bubbletea
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	tasks         []Task
	selectedIndex int

	inputMode bool
	inputText string
}

func initialModel() model {
	tasks, _ := loadTasks()

	return model{
		tasks:         tasks,
		selectedIndex: 0,
		inputMode:     false,
		inputText:     "",
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.KeyMsg:

		// --- INPUT MODE ---
		if m.inputMode {

			switch msg.String() {

			case "enter":

				if m.inputText != "" {

					id := len(m.tasks) + 1

					newTask := Task{
						ID:    id,
						Title: m.inputText,
						Done:  false,
					}

					m.tasks = append(m.tasks, newTask)
					saveTasks(m.tasks)
				}

				m.inputText = ""
				m.inputMode = false

			case "backspace":

				if len(m.inputText) > 0 {
					m.inputText = m.inputText[:len(m.inputText)-1]
				}

			case "esc":
				m.inputMode = false
				m.inputText = ""

			default:
				m.inputText += msg.String()
			}

			return m, nil
		}

		// --- NORMAL MODE ---
		switch msg.String() {

		case "q", "ctrl+c":
			return m, tea.Quit

		case "up":
			if m.selectedIndex > 0 {
				m.selectedIndex--
			}

		case "down":
			if m.selectedIndex < len(m.tasks)-1 {
				m.selectedIndex++
			}

		case "enter":

			if len(m.tasks) > 0 {
				m.tasks[m.selectedIndex].Done = true
				saveTasks(m.tasks)
			}

		case "d":

			if len(m.tasks) > 0 {

				i := m.selectedIndex

				m.tasks = append(m.tasks[:i], m.tasks[i+1:]...)

				if m.selectedIndex > 0 {
					m.selectedIndex--
				}

				saveTasks(m.tasks)
			}

		case "a":

			m.inputMode = true
			m.inputText = ""
		}
	}

	return m, nil
}

func (m model) View() string {

	if m.inputMode {
		return fmt.Sprintf("\nAdd task: %s\n(enter to save, esc to cancel)\n", m.inputText)
	}

	if len(m.tasks) == 0 {
		return "\nNo tasks yet\n\nPress 'a' to add a task\n"
	}

	s := "Tasks\n\n"

	for i, task := range m.tasks {

		cursor := " "
		if i == m.selectedIndex {
			cursor = ">"
		}

		status := "[ ]"
		if task.Done {
			status = "[X]"
		}

		s += fmt.Sprintf("%s %s %s\n", cursor, status, task.Title)
	}

	s += "\n↑/↓ move • enter done • d delete • a add • q quit\n"

	return s
}

func main() {

	if len(os.Args) > 1 {
		fmt.Println("Run without arguments for interactive mode")
		return
	}

	p := tea.NewProgram(initialModel())

	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
