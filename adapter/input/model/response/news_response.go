package response

type NewsResponse struct {
	Status       string    `json:"status"`
	TotalResults string    `json:"total_results"`
	Articles     []Article `json:"articles"`
}

type Article struct {
	Source      ArticleSourceResponse `json:"source"`
	Author      string                `json:"author"`
	Title       string                `json:"title"`
	Description string                `json:"description"`
	URL         string                `json:"url"`
	URLToImage  string                `json:"url_to_image"`
	PublishedAt string                `json:"published_at"`
	Content     string                `json:"content"`
}

type ArticleSourceResponse struct {
	ID   *string `json:"id"`
	Name string  `json:"name"`
}
