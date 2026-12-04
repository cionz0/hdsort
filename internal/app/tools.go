package app

// ReviewTool is one job in the review rail.
// Directory tools apply to the selected directory.
// The others list groups from the whole scan.
type ReviewTool struct {
	Name      string
	Directory bool
}

// ReviewTools is the rail, in order. A name appears once.
func ReviewTools() []ReviewTool {
	return []ReviewTool{
		{Name: "Duplicates"},
		{Name: "Similar"},
		{Name: "Make space", Directory: true},
		{Name: "Empty", Directory: true},
		{Name: "Temporary", Directory: true},
		{Name: "Does not open", Directory: true},
		{Name: "Arrange by type", Directory: true},
	}
}
