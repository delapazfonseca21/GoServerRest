package models

type WebsocketMessage struct {
	Type   string      `json:"type"`
	Pyload interface{} `json:"payload"`
}
