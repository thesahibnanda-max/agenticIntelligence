package enums

type TaskKind string

const (
	BuildingTask    TaskKind = "BUILDING"
	FixingTask      TaskKind = "FIXING"
	ExploringTask   TaskKind = "EXPLORING"
	ResearchingTask TaskKind = "RESEARCHING"
	RunningTask     TaskKind = "RUNNING"
	OtherTask       TaskKind = "OTHER"
	AnsweringTask   TaskKind = "ANSWERING"
)
