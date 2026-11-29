package task

// Repository is the task repository interface
type Repository interface {
	Get(id string) (*Task, error)
	List() ([]*Task, error)
	Save(task *Task) error
	Delete(id string) error
}
