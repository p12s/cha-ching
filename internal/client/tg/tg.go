package tg

//go:generate mockgen -destination mock/mock.go -package tg github.com/p12s/cha-ching/internal/client/tg Messager,Updater
type Telegram interface {
	Messager
	Updater
}

type Tg struct {
	Messager
	Updater
}

func NewTg(client *Client) *Tg {
	return &Tg{
		Messager: NewTgMessage(client),
		Updater:  NewTgUpdate(client),
	}
}
