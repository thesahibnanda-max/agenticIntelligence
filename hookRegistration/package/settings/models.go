package settings

type Hook struct {
	Event   string   `json:"-"`
	Type    string   `json:"type"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Timeout uint     `json:"timeout"`
}

type Params struct {
	Path            string
	BackupDirectory string
	Program         string
	Hooks           []Hook
}

type Result struct {
	HasChanged bool
	BackupPath string
	Warnings   []string
}

type hookGroup struct {
	Hooks []Hook `json:"hooks"`
}

type node struct {
	key      string
	keyStart int
	start    int
	end      int
	kind     rune
	value    any
	children []*node
}
