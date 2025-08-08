package models

type User struct {
	// en este código se manejara como Username pero para cuando viaje com ojson como username
	Username string `json:"username"`
	Password string `json:"password"`
}