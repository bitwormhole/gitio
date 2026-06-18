package plugins

type PlugIn interface {
	Registration() *Registration

	Create() *Holder
}
