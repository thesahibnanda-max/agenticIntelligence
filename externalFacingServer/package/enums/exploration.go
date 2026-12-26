package enums

type CallResult string

const (
	SucceededResult CallResult = "SUCCEEDED"
	FailedResult    CallResult = "FAILED"
	UnknownResult   CallResult = "UNKNOWN"
)

func (r CallResult) IsValid() bool {
	switch r {
	case SucceededResult, FailedResult, UnknownResult:
		return true
	}
	return false
}

type CallOrder string

const (
	NewestFirst  CallOrder = "NEWEST"
	OldestFirst  CallOrder = "OLDEST"
	SlowestFirst CallOrder = "SLOWEST"
)

func (o CallOrder) IsValid() bool {
	switch o {
	case NewestFirst, OldestFirst, SlowestFirst:
		return true
	}
	return false
}

type CallField string

const (
	ToolField    CallField = "tool"
	TargetField  CallField = "target"
	TypeField    CallField = "type"
	ModelField   CallField = "model"
	EffortField  CallField = "effort"
	ProjectField CallField = "project_id"
	AgentField   CallField = "agent"
	ResultField  CallField = "result"
)

func (f CallField) IsValid() bool {
	switch f {
	case ToolField, TargetField, TypeField, ModelField, EffortField, ProjectField, AgentField, ResultField:
		return true
	}
	return false
}

type FunnelScope string

const (
	TaskScope    FunnelScope = "TASK"
	SessionScope FunnelScope = "SESSION"
)

func (s FunnelScope) IsValid() bool {
	return s == TaskScope || s == SessionScope
}

type SessionOrder string

const (
	NewestSessionFirst     SessionOrder = "NEWEST"
	LongestSessionFirst    SessionOrder = "LONGEST"
	MostFailedSessionFirst SessionOrder = "MOST_FAILED"
)

func (o SessionOrder) IsValid() bool {
	switch o {
	case NewestSessionFirst, LongestSessionFirst, MostFailedSessionFirst:
		return true
	}
	return false
}
