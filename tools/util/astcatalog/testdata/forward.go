package example

// Parent contains an interface declared later in the file.
//
//	{{.First | sql}} {{.Rest | sqlJoin ", "}}
type Parent struct {
	// pos = First.pos
	// end = Rest[$].end || First.end

	First Child
	Rest  []Child
}

type Child interface {
	isChild()
}
