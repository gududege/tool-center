package plugin

// ParameterKind is the parameter mapping kind
type ParameterKind string

const (
	ArgumentKind      ParameterKind = "argument"
	ArgumentArrayKind ParameterKind = "argument-array"
	OptionKind        ParameterKind = "option"
	OptionArrayKind   ParameterKind = "option-array"
	SwitchKind        ParameterKind = "switch"
	BoolOptionKind    ParameterKind = "bool-option"
	DualSwitchKind    ParameterKind = "dual-switch"
)

// ParameterMapping maps a form field to a CLI parameter
type ParameterMapping struct {
	Field        string
	Kind         ParameterKind
	Flag         string
	Style        string // repeat | join | equals
	Separator    string
	TrueFlag     string
	FalseFlag    string
	DefaultValue any
}
