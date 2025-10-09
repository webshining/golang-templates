package users

type userRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
