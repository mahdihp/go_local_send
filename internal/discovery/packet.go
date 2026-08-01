package discovery

type HelloPacket struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Port    int    `json:"port"`
	OS      string `json:"os"`
	Version string `json:"version"`
}
