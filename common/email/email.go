package email

import "context"

type Message struct {
	From    string
	To      []string
	Subject string
	Body    string
	HTML    bool
}

type Sender interface {
	Send(context.Context, Message) error
}
