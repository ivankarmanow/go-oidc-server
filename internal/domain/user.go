package domain

type RightType string

const (
	RightTypeBool         RightType = "bool"
	RightTypeInt          RightType = "int"
	RightTypeString       RightType = "string"
	RightTypeArrayString  RightType = "array_string"
	RightTypeArrayInteger RightType = "array_int"
)

type Right struct {
	Id    int       `json:"id"`
	Name  string    `json:"name"`
	Type  RightType `json:"type"`
	Value any       `json:"value"`
}

type User struct {
	Id       int     `json:"id"`
	Name     string  `json:"name"`
	Email    string  `json:"email"`
	Password string  `json:"password"`
	Rights   []Right `json:"rights"`
}
