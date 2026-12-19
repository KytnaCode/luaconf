package custom

import (
	"io"
)

// TaskKind is the kind of scheduled Lua task. Used to implement [LuaTask].
//
//go:generate go tool stringer -type=TaskKind
type TaskKind uint

// Lua task kinds.
const (
	TaskString TaskKind = iota
	TaskFile
	TaskReader
)

// Scheduler allow scheduling different types of [LuaTask].
//
// Example:
//
//		s := NewScheduler(0)
//
//		s.ScheduleFile("/my/file/path.lua")
//		s.ScheduleString("print(\"Hello world!\")")
//		s.ScheduleReader(strings.NewReader("print(\"hello again!\")"))
//
//	 for _, task := range s.Tasks {
//	   // Do something with tasks.
//	 }
type Scheduler struct {
	// Tasks are scheduled tasks in order of insertion.
	Tasks []LuaTask
}

// NewScheduler creates a new [Scheduler] with its tasks slice preallocated with the given capacity.
func NewScheduler(capacity int) *Scheduler {
	return &Scheduler{
		Tasks: make([]LuaTask, 0, capacity),
	}
}

// Schedule schedules a [LuaTask].
func (s *Scheduler) Schedule(t LuaTask) {
	s.Tasks = append(s.Tasks, t)
}

// ScheduleFile creates and schedules a [LuaTaskFile].
func (s *Scheduler) ScheduleFile(path string) {
	s.Tasks = append(s.Tasks, LuaTaskFile(path))
}

// ScheduleString creates and schedules a [LuaTaskString].
func (s *Scheduler) ScheduleString(str string) {
	s.Tasks = append(s.Tasks, LuaTaskString(str))
}

// ScheduleReader creates and schedules a [LuaTaskReader].
func (s *Scheduler) ScheduleReader(reader io.Reader) {
	s.Tasks = append(s.Tasks, LuaTaskReader{reader})
}

// LuaTask is a task scheduled by the user to be executed when sourcing configuration. Use a switch on type or Kind
// method to get its inner value.
type LuaTask interface {
	Kind() TaskKind
}

// LuaTaskString is a [LuaTask] for a string of code.
type LuaTaskString string

// Kind returns [TaskString]. Implements [LuaTask].
func (t LuaTaskString) Kind() TaskKind {
	return TaskString
}

// LuaTaskFile is a [LuaTask] for a Lua file.
type LuaTaskFile string

// Kind returns [TaskFile]. Implements [LuaTask].
func (t LuaTaskFile) Kind() TaskKind {
	return TaskFile
}

// LuaTaskReader is a [LuaTask] for an [io.Reader].
type LuaTaskReader struct {
	io.Reader
}

// Kind returns [TaskReader]. Implements [LuaTask].
func (t LuaTaskReader) Kind() TaskKind {
	return TaskReader
}
