package dto

type IDto interface {
	GetDtoMarker() string
}

type DtoBase struct{}

func (d *DtoBase) GetDtoMarker() string { return "" }

type EntityDto struct {
	DtoBase
	Id string `json:"id"`
}

type EntityDtoOf[T any] struct {
	DtoBase
	Id T `json:"id"`
}

type PagedResultDto[T any] struct {
	DtoBase
	Items       []T   `json:"items"`
	TotalCount  int64 `json:"totalCount"`
	CurrentPage int   `json:"currentPage"`
	PageSize    int   `json:"pageSize"`
	TotalPages  int   `json:"totalPages"`
}

func NewPagedResult[T any](items []T, total int64, page, size int) *PagedResultDto[T] {
	totalPages := int(total) / size
	if int(total)%size > 0 {
		totalPages++
	}
	return &PagedResultDto[T]{
		Items:       items,
		TotalCount:  total,
		CurrentPage: page,
		PageSize:    size,
		TotalPages:  totalPages,
	}
}

type ListResultDto[T any] struct {
	DtoBase
	Items []T `json:"items"`
}

func NewListResult[T any](items []T) *ListResultDto[T] {
	return &ListResultDto[T]{Items: items}
}

type PagedAndSortedResultRequestDto struct {
	DtoBase
	SkipCount      int    `form:"skipCount" json:"skipCount"`
	MaxResultCount int    `form:"maxResultCount" json:"maxResultCount"`
	Sorting        string `form:"sorting" json:"sorting"`
}

func (p *PagedAndSortedResultRequestDto) GetSkipCount() int      { return p.SkipCount }
func (p *PagedAndSortedResultRequestDto) GetMaxResultCount() int { return p.MaxResultCount }
func (p *PagedAndSortedResultRequestDto) GetSorting() string     { return p.Sorting }

type PagedResultRequestDto struct {
	SkipCount      int `form:"skipCount" json:"skipCount"`
	MaxResultCount int `form:"maxResultCount" json:"maxResultCount"`
}

func (p *PagedResultRequestDto) GetSkipCount() int      { return p.SkipCount }
func (p *PagedResultRequestDto) GetMaxResultCount() int { return p.MaxResultCount }

type ListResultRequestDto struct {
	Sorting string `form:"sorting" json:"sorting"`
}

func (l *ListResultRequestDto) GetSorting() string { return l.Sorting }

type CreationAuditedEntityDto struct {
	DtoBase
	CreatorId    string `json:"creatorId"`
	CreationTime string `json:"creationTime"`
}

type ModificationAuditedEntityDto struct {
	DtoBase
	LastModifierId       string `json:"lastModifierId"`
	LastModificationTime string `json:"lastModificationTime"`
}

type FullAuditedEntityDto struct {
	CreatorId            string `json:"creatorId"`
	CreationTime         string `json:"creationTime"`
	LastModifierId       string `json:"lastModifierId"`
	LastModificationTime string `json:"lastModificationTime"`
}
