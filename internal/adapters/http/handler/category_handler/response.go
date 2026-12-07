package category_handler

type categoryResponse struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	NormalizedName string `json:"normalized_name"`
	Icon           string `json:"icon"`
	Description    string `json:"description"`
}

type categoryListItemResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
}
