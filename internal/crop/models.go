package crop

type Request struct {
	ImageURL string `json:"imageUrl"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

type Response struct {
	CroppedImageURL string `json:"croppedImageUrl"`
}
