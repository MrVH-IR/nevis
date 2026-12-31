package explorer

type Entry struct {
	Name      string
	Path      string
	IsDir     bool
	IsSymlink bool
}
