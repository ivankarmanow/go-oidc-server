package domain

type AuthCode struct {
	Id          int         `db:"id"`
	Code        string      `db:"code"`
	ClientId    int         `db:"client_id"`
	UserId      int         `db:"user_id"`
	RedirectUri string      `db:"redirect_uri"`
	Scope       StringSlice `db:"scope"`
	Nonce       string      `db:"nonce"`
	CreatedAt   SQLiteTime  `db:"created_at"`
	ExpiresAt   SQLiteTime  `db:"expires_at"`
	Used        bool        `db:"used"`
}
