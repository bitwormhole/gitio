package paths

type Ref interface {
	Path() Path

	String() string
}
