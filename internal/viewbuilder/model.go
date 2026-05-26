package viewbuilder

type ViewSet struct {
	Views []View
}

type View struct {
	Key         string
	Title       string
	Description string
	Type        ViewType
	ScopeID     string

	ElementIDs  []string
	RelationIDs []string

	AutoLayout bool
}

type ViewType string

const (
	ViewSystemContext ViewType = "systemContext"
	ViewContainer     ViewType = "container"
	ViewComponent     ViewType = "component"
)

func NewSystemContextView(key string, title string, description string) View {
	return View{
		Key:         key,
		Title:       title,
		Description: description,
		Type:        ViewSystemContext,
		ScopeID:     "main_system",
		AutoLayout:  true,
	}
}

func NewContainerView(key string, title string, description string) View {
	return View{
		Key:         key,
		Title:       title,
		Description: description,
		Type:        ViewContainer,
		ScopeID:     "main_system",
		AutoLayout:  true,
	}
}

func NewComponentView(key string, title string, description string, scopeID string) View {
	return View{
		Key:         key,
		Title:       title,
		Description: description,
		Type:        ViewComponent,
		ScopeID:     scopeID,
		AutoLayout:  true,
	}
}
