package paths

// 以字符串形式表示一个路径
type Path string

func (p Path) String() string {
	return string(p)
}

func (p Path) Normalize() Path {
	return "todo"
}

func (p Path) Native() Path {
	return "todo"
}
