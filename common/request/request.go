package request

type Page struct {
	Page     int32 `json:"page" yaml:"page"`
	PageSize int32 `json:"page_size" yaml:"page_size"`
}

func (p Page) Normalize(defaultSize, maxSize int32) (int32, int32) {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = defaultSize
	}
	if p.PageSize > maxSize {
		p.PageSize = maxSize
	}
	return p.Page, p.PageSize
}
