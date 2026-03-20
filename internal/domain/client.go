package domain

type Client struct {
	Id           int         `db:"id" json:"id"`
	Name         string      `db:"name" json:"name"`
	ClientId     string      `db:"client_id" json:"client_id"`
	ClientSecret string      `db:"client_secret" json:"client_secret"`
	RedirectUrls StringSlice `db:"redirect_urls" json:"redirect_urls"`
	Scopes       StringSlice `db:"scopes" json:"scopes"`
	CreatedAt    SQLiteTime  `db:"created_at" json:"created_at"`
}
