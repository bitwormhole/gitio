package plugins

type Registration struct {
	Name    string
	Enabled bool
	Type    TypeName
	PlugIn  PlugIn
}
