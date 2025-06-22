package tg

//go:generate mockgen -destination mock/mock.go -package tg github.com/p12s/cha-ching/internal/client/tg Messager
type Telegram interface {
	Messager
}

type Tg struct {
	Messager
}

func NewTg(client *Client) *Tg {
	return &Tg{
		Messager: NewTgMessage(client),
	}
}
