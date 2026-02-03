package meta

type PageMeta struct {
	Title       string
	Description string
	Keywords    string
	OGImage     string
	Path        string
	SiteName    string
	SiteURL     string
}

func NewPageMeta(title, description string) PageMeta {
	return PageMeta{
		Title:       title,
		Description: description,
	}
}
